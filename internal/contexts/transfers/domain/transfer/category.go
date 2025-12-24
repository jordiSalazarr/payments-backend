package transfer

// Category is a value object representing transfer categories
type Category string

const (
	CategoryFood        Category = "FOOD"
	CategoryHouse       Category = "HOUSE"
	CategorySupermarket Category = "SUPERMARKET"
	CategoryAnimals     Category = "ANIMALS"
	CategoryLeisure     Category = "LEISURE"
)

var allCategories = []Category{
	CategoryFood,
	CategoryHouse,
	CategorySupermarket,
	CategoryAnimals,
	CategoryLeisure,
}

// NewCategory creates a new Category value object with validation
func NewCategory(value string) (Category, error) {
	cat := Category(value)
	if !cat.IsValid() {
		return "", ErrInvalidCategory
	}
	return cat, nil
}

// IsValid checks if the category is one of the allowed values
func (c Category) IsValid() bool {
	for _, v := range allCategories {
		if v == c {
			return true
		}
	}
	return false
}

// String returns the string representation
func (c Category) String() string {
	return string(c)
}
