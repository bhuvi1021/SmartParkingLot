package domain

import "fmt"

// Money represents USD cents.
type Money int64

func NewMoneyFromCents(cents int64) (Money, error) {
	if cents < 0 {
		return 0, fmt.Errorf("money cannot be negative: %d", cents)
	}

	return Money(cents), nil
}

func MustMoneyFromCents(cents int64) Money {
	m, err := NewMoneyFromCents(cents)
	if err != nil {
		panic(err)
	}

	return m
}

func (m Money) Cents() int64 {
	return int64(m)
}

func (m Money) IsNegative() bool {
	return m < 0
}
