// Package weather provides forcast the current weather condition of various cities in Goblioncus.
package weather

var (
	// CurrentCondition of the city.
	CurrentCondition string
	// CurrentLocation of the city.
	CurrentLocation  string
)

// Forecast function provides weather forecast for the city based on location and condition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
