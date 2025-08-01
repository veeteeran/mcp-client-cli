package calculator

import "fmt"

func TipAmount(bill float64, percentage float64) (float64, error) {
	if bill < 0 {
		err := fmt.Errorf("bill amount cannot be negative, received: %.2f", bill)
		return 0, err
	}

	if percentage < 0 {
		err := fmt.Errorf("percentage amount cannot be negative, received: %.2f", percentage)
		return 0, err
	}

	tipAmount := bill * percentage

	return tipAmount, nil
}
