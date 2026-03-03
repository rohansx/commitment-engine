package timing

// Config controls cooldown periods, quiet hours, and escalation behavior.
type Config struct {
	// CooldownDays is the minimum number of days between nudges for the same
	// commitment. Default: 3.
	CooldownDays int

	// QuietHourStart is the first hour (0-23) of the working window. Nudges
	// outside the window are held for the daily brief. Default: 9 (9am).
	QuietHourStart int

	// QuietHourEnd is the last hour (exclusive) of the working window. Nudges
	// at or after this hour are held for the daily brief. Default: 19 (7pm).
	QuietHourEnd int

	// Timezone is an IANA timezone name used to evaluate quiet hours.
	// Default: "UTC".
	Timezone string

	// WeekendQuiet suppresses immediate nudges on Saturdays and Sundays.
	// Default: true.
	WeekendQuiet bool
}

// DefaultConfig returns safe, conservative defaults.
func DefaultConfig() Config {
	return Config{
		CooldownDays:   3,
		QuietHourStart: 9,
		QuietHourEnd:   19,
		Timezone:       "UTC",
		WeekendQuiet:   true,
	}
}
