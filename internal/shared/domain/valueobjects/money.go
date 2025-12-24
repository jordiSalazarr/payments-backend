package valueobjects

import (
	"errors"
	"fmt"
)

var (
	// ErrNegativeAmount is returned when trying to create Money with a negative amount
	ErrNegativeAmount = errors.New("money amount cannot be negative")

	// ErrInvalidCurrency is returned when trying to create Money with an invalid currency
	ErrInvalidCurrency = errors.New("invalid currency code")

	// ErrCurrencyMismatch is returned when performing operations on Money with different currencies
	ErrCurrencyMismatch = errors.New("currency mismatch: cannot operate on different currencies")

	// ErrInsufficientFunds is returned when trying to subtract more money than available
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// Money represents a monetary amount with a currency.
// It is a value object - immutable and compared by value, not identity.
//
// Amount is stored as the smallest currency unit (cents for USD, pence for GBP, etc.)
// Currency follows ISO 4217 standard (USD, EUR, GBP, etc.)
//
// Example:
//
//	money, err := NewMoney(1000, "USD")  // $10.00
//	if err != nil {
//	    return err
//	}
type Money struct {
	amount   int64
	currency string
}

// NewMoney creates a new Money value object with validation.
// Amount should be in the smallest currency unit (cents, etc.)
// Currency should be a valid ISO 4217 code (USD, EUR, GBP, etc.)
func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrNegativeAmount
	}

	if !isValidCurrency(currency) {
		return Money{}, ErrInvalidCurrency
	}

	return Money{
		amount:   amount,
		currency: currency,
	}, nil
}

// MustNewMoney creates Money and panics on error.
// Use this only when you're certain the values are valid (e.g., in tests).
func MustNewMoney(amount int64, currency string) Money {
	m, err := NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// ZeroMoney creates a Money instance with zero amount for the given currency.
func ZeroMoney(currency string) (Money, error) {
	return NewMoney(0, currency)
}

// Amount returns the monetary amount in the smallest currency unit
func (m Money) Amount() int64 {
	return m.amount
}

// Currency returns the ISO 4217 currency code
func (m Money) Currency() string {
	return m.currency
}

// Add returns a new Money by adding the other Money to this one.
// Returns an error if currencies don't match.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}

	return Money{
		amount:   m.amount + other.amount,
		currency: m.currency,
	}, nil
}

// Subtract returns a new Money by subtracting the other Money from this one.
// Returns an error if currencies don't match or if the result would be negative.
func (m Money) Subtract(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}

	if m.amount < other.amount {
		return Money{}, ErrInsufficientFunds
	}

	return Money{
		amount:   m.amount - other.amount,
		currency: m.currency,
	}, nil
}

// Multiply returns a new Money by multiplying this Money by a factor.
func (m Money) Multiply(factor int64) Money {
	return Money{
		amount:   m.amount * factor,
		currency: m.currency,
	}
}

// Equals checks if two Money values are equal (same amount and currency)
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

// IsZero returns true if the amount is zero
func (m Money) IsZero() bool {
	return m.amount == 0
}

// IsPositive returns true if the amount is greater than zero
func (m Money) IsPositive() bool {
	return m.amount > 0
}

// GreaterThan returns true if this Money is greater than the other.
// Returns false if currencies don't match.
func (m Money) GreaterThan(other Money) bool {
	if m.currency != other.currency {
		return false
	}
	return m.amount > other.amount
}

// GreaterThanOrEqual returns true if this Money is greater than or equal to the other.
// Returns false if currencies don't match.
func (m Money) GreaterThanOrEqual(other Money) bool {
	if m.currency != other.currency {
		return false
	}
	return m.amount >= other.amount
}

// LessThan returns true if this Money is less than the other.
// Returns false if currencies don't match.
func (m Money) LessThan(other Money) bool {
	if m.currency != other.currency {
		return false
	}
	return m.amount < other.amount
}

// String returns a string representation of the Money
func (m Money) String() string {
	return fmt.Sprintf("%d %s", m.amount, m.currency)
}

// isValidCurrency validates the currency code.
// For now, we accept common ISO 4217 codes.
// This can be expanded to validate against a full list if needed.
func isValidCurrency(currency string) bool {
	if len(currency) != 3 {
		return false
	}

	// List of common currencies (expand as needed)
	validCurrencies := map[string]bool{
		"USD": true, // US Dollar
		"EUR": true, // Euro
		"GBP": true, // British Pound
		"JPY": true, // Japanese Yen
		"CHF": true, // Swiss Franc
		"CAD": true, // Canadian Dollar
		"AUD": true, // Australian Dollar
		"CNY": true, // Chinese Yuan
		"INR": true, // Indian Rupee
		"BRL": true, // Brazilian Real
		"MXN": true, // Mexican Peso
		"ZAR": true, // South African Rand
		"SEK": true, // Swedish Krona
		"NOK": true, // Norwegian Krone
		"DKK": true, // Danish Krone
		"PLN": true, // Polish Zloty
		"RUB": true, // Russian Ruble
		"KRW": true, // South Korean Won
	}

	return validCurrencies[currency]
}
