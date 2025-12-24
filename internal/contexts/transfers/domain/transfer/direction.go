package transfer

// Direction is a value object representing the transfer direction
type Direction string

const (
	DirectionIncome  Direction = "INCOME"
	DirectionExpense Direction = "EXPENSE"
)

// NewDirection creates a new Direction value object
func NewDirection(value string) Direction {
	return Direction(value)
}

// String returns the string representation
func (d Direction) String() string {
	return string(d)
}

// IsIncome checks if the direction is INCOME
func (d Direction) IsIncome() bool {
	return d == DirectionIncome
}

// IsExpense checks if the direction is EXPENSE
func (d Direction) IsExpense() bool {
	return d == DirectionExpense
}
