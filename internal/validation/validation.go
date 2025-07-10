package validation

import "fmt"

func ValidateGetForecastParams(latitude float64, longitude float64) error {
	if latitude > 90 || latitude < -90 {
		return fmt.Errorf("latitude %f is not valid", latitude)
	}

	if longitude > 180 || longitude < -180 {
		return fmt.Errorf("longitude %f is not valid", longitude)
	}

	return nil
}
