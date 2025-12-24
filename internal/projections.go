package internal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/kurrent-io/KurrentDB-Client-Go/kurrentdb"
	"payments.jordilaia.app/internal/shared/infrastructure/postgresql"
)

type Handler func(ctx context.Context, tx *sql.Tx, e *kurrentdb.RecordedEvent) error

func Unmarshal[T any](b []byte, out *T) error { return json.Unmarshal(b, out) }

type Options struct {
	// Filtros de suscripción (elige uno o ninguno)
	EventTypes     []string // si no está vacío => filtra por tipos de evento
	StreamPrefixes []string // si no está vacío => filtra por prefijos de stream (categorías)

	BatchSize      int  // commit por evento (1) o en lotes (>1). Por simplicidad, hacemos commit por evento.
	DeduplicateIDs bool // usa tabla processed_events para idempotencia fuerte

	// Si quieres iniciar desde 0 aunque haya offset previo
	ForceFromStart bool
}

func Handle(eventType string, h Handler) (string, Handler) { return eventType, h }

type registered struct {
	name     string
	opts     Options
	handlers map[string]Handler
}

type Runner struct {
	es  *kurrentdb.Client
	db  *sql.DB
	log func(string, ...any)

	mu          sync.Mutex
	projectors  []registered
	startedOnce bool
}

// NewRunner: inyecta clientes compartidos (KurrentDB/EventStore y PostgreSQL)
func NewRunner() (*Runner, *sql.DB, error) {

	connectionURI := os.Getenv("KURRENT_URI")
	settings, err := kurrentdb.ParseConnectionString(connectionURI)
	if err != nil {
		return nil, nil, err
	}
	es, err := kurrentdb.NewClient(settings)
	if err != nil {
		return nil, nil, err
	}
	logger := func(format string, args ...any) { log.Printf(format, args...) }
	db, err := postgresql.NewPostgres(nil)
	if err != nil {
		return nil, nil, err
	}
	return &Runner{es: es, db: db, log: logger}, db, nil
}

// Register: añade un proyector con nombre, opciones y los handlers por tipo de evento.
// Ejemplo:
//
//	r.Register("assessments_v1", projection.Options{EventTypes: []string{"AssessmentCreated"}}, projection.Handle("AssessmentCreated", OnAssessmentCreated))
func (r *Runner) Register(name string, opts Options, pairs ...interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.startedOnce {
		panic("projection.Runner: Register must be called before Run")
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = 1
	}
	hm := make(map[string]Handler)
	for i := 0; i < len(pairs); i++ {
		switch v := pairs[i].(type) {
		case string:
			if i+1 >= len(pairs) {
				panic("projection.Register: missing handler for eventType")
			}
			h, ok := pairs[i+1].(Handler)
			if !ok {
				panic("projection.Register: second element must be a Handler")
			}
			hm[v] = h
			i++
		default:
			panic("projection.Register: expected pairs of (string, Handler)")
		}
	}
	r.projectors = append(r.projectors, registered{
		name:     name,
		opts:     opts,
		handlers: hm,
	})
}

// Run: arranca todos los proyectores y bloquea hasta ctx.Done() o error.
// Sugerencia: lánzalo en su propia goroutine si no quieres bloquear.
func (r *Runner) Run(ctx context.Context) error {
	r.mu.Lock()
	r.startedOnce = true
	projectors := append([]registered(nil), r.projectors...) // copia
	r.mu.Unlock()

	errc := make(chan error, len(projectors))
	wg := &sync.WaitGroup{}

	for _, p := range projectors {
		wg.Add(1)
		go func(p registered) {
			defer wg.Done()
			if err := r.runOne(ctx, p); err != nil && !errors.Is(err, context.Canceled) {
				errc <- fmt.Errorf("[%s] projector error: %w", p.name, err)
			}
		}(p)
	}

	// Espera por error o cancelación
	select {
	case <-ctx.Done():
		// esperamos a que salgan los workers (suscripciones cerrarán por ctx)
		wg.Wait()
		return ctx.Err()
	case err := <-errc:
		// cancelamos a todos
		if cancelCtx, ok := ctx.(interface{ Done() <-chan struct{} }); ok {
			_ = cancelCtx // ya está cancelable
		}
		return err
	}
}

func (r *Runner) runOne(ctx context.Context, p registered) error {
	r.log("[proj:%s] starting (opts: %+v)", p.name, p.opts)

	// Cargar offset
	fromPos, err := r.loadOffset(ctx, p.name)
	if err != nil {
		return err
	}
	if p.opts.ForceFromStart {
		fromPos = 0
	}

	// Construir filtros
	var subOpts kurrentdb.SubscribeToAllOptions
	subOpts.ResolveLinkTos = true
	subOpts.From = kurrentdb.Position{Commit: uint64(fromPos), Prepare: uint64(fromPos)}

	// Por defecto, prefiero EventTypeFilter
	if len(p.opts.EventTypes) > 0 {
		subOpts.Filter = &kurrentdb.SubscriptionFilter{
			Type:     kurrentdb.EventFilterType,
			Prefixes: p.opts.EventTypes,
		}
	} else if len(p.opts.StreamPrefixes) > 0 {
		subOpts.Filter = &kurrentdb.SubscriptionFilter{
			Type:     kurrentdb.StreamFilterType,
			Prefixes: p.opts.StreamPrefixes,
		}
	}

	sub, err := r.es.SubscribeToAll(ctx, subOpts)
	if err != nil {
		return fmt.Errorf("SubscribeToAll: %w", err)
	}
	defer sub.Close()

	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			r.log("[proj:%s] stopping (context canceled)", p.name)
			return ctx.Err()

		case <-tick.C:
			// Aquí podrías exportar métricas de lag si tienes posición global
			// r.log("[proj:%s] heartbeat ok", p.name)

		default:
			msg := sub.Recv()
			if msg == nil {
				continue
			}
			if dropped := msg.SubscriptionDropped; dropped != nil {
				return fmt.Errorf("subscription dropped: %v", dropped.Error)
			}
			if msg.EventAppeared == nil {
				continue
			}
			if err := r.applyOne(ctx, p, msg.EventAppeared.Event); err != nil {
				// Estrategia simple: retornar error y dejar que tu supervisor reinicie el proceso.
				// También podrías aplicar un backoff y continuar.
				return err
			}
		}
	}
}

func (r *Runner) applyOne(ctx context.Context, p registered, re *kurrentdb.RecordedEvent) (err error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Deduplicación fuerte opcional por event_id
	// Check if event was already processed by this projector
	if p.opts.DeduplicateIDs {
		var alreadyProcessed bool
		err = tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM processed_events WHERE projector_name = $1 AND event_id = $2)`,
			p.name, re.EventID).Scan(&alreadyProcessed)
		if err != nil {
			return fmt.Errorf("check processed event: %w", err)
		}

		// Skip processing if already processed
		if alreadyProcessed {
			r.log("[proj:%s] skipping already processed event %s", p.name, re.EventID)
			// Still update offset and commit to move forward
			if err = r.updateOffset(ctx, tx, p.name, int64(re.Position.Commit)); err != nil {
				return err
			}
			return tx.Commit()
		}

		// Mark as processed before handling (at-most-once processing)
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO processed_events(projector_name, event_id, processed_at)
			 VALUES ($1, $2, now())`,
			p.name, re.EventID); err != nil {
			return fmt.Errorf("mark event processed: %w", err)
		}
	}

	// Handler por tipo de evento (si no existe, simplemente checkpoint)
	h, ok := p.handlers[re.EventType]
	if ok {
		if err = h(ctx, tx, re); err != nil {
			return fmt.Errorf("handler(%s): %w", re.EventType, err)
		}
	}

	// Actualizar offset (commit position)
	if err = r.updateOffset(ctx, tx, p.name, int64(re.Position.Commit)); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Runner) loadOffset(ctx context.Context, projectorName string) (int64, error) {
	var pos int64
	err := r.db.QueryRowContext(ctx,
		`SELECT last_commit_pos FROM projection_offsets WHERE projector_name=$1`,
		projectorName).Scan(&pos)
	if errors.Is(err, sql.ErrNoRows) {
		_, _ = r.db.ExecContext(ctx,
			`INSERT INTO projection_offsets(projector_name, last_commit_pos)
			 VALUES ($1, 0)
			 ON CONFLICT (projector_name) DO NOTHING`, projectorName)
		return 0, nil
	}
	return pos, err
}

func (r *Runner) updateOffset(ctx context.Context, tx *sql.Tx, projectorName string, commitPos int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO projection_offsets(projector_name, last_commit_pos)
		VALUES ($1, $2)
		ON CONFLICT (projector_name)
		DO UPDATE SET last_commit_pos = GREATEST(projection_offsets.last_commit_pos, EXCLUDED.last_commit_pos),
				      updated_at = now()`,
		projectorName, commitPos)
	return err
}
