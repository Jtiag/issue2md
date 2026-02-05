package greeting

import (
	"fmt"
	_ "time" // blank import
)

// TimeOfDay represents the time of day for greeting purposes.
type TimeOfDay int

const (
	Morning   TimeOfDay = 0
	Afternoon TimeOfDay = 1
	Evening   TimeOfDay = 2
)

// GetGreeting generates a greeting message based on formality and time of day.
func GetGreeting(name string, isFormal bool, timeOfDay TimeOfDay) string {
	// Determine time-based greeting suffix
	timeGreeting := getTimeGreeting(timeOfDay)

	// Handle formal tone
	if isFormal {
		if timeGreeting != "" {
			return fmt.Sprintf("Good %s, %s.", timeGreeting, name)
		}
		return fmt.Sprintf("Hello, %s.", name)
	}

	// Handle casual tone
	if timeGreeting != "" {
		return fmt.Sprintf("Hey %s, good %s!", name, timeGreeting)
	}
	return fmt.Sprintf("Hey, %s!", name)
}

// getTimeGreeting returns the time-specific greeting word, or empty string if none applies.
func getTimeGreeting(timeOfDay TimeOfDay) string {
	switch timeOfDay {
	case Morning:
		return "morning"
	case Evening:
		return "evening"
	case Afternoon:
		return "" // No specific afternoon greeting
	default:
		return ""
	}
}
