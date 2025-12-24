package internal

type Tx interface {
	Commit() error
	RollbAck() error
}

type UnitOfWork interface {
	Begin() (Tx, error)
}

type MockTX struct {
	committed  bool
	rolledBack bool
}

func (tx *MockTX) Commit() error {
	tx.committed = true
	return nil
}

func (tx *MockTX) RollbAck() error {
	tx.rolledBack = true
	return nil
}

type MockUnitOfWork struct{}

func NewMockUnitOfWork() *MockUnitOfWork {
	return &MockUnitOfWork{}
}

func (uow *MockUnitOfWork) Begin() (Tx, error) {
	return &MockTX{}, nil
}
