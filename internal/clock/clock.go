
package clock

import "time"

func ParseLocal(layout, value string, loc *time.Location) (time.Time, error) {
	// BUG: ignores loc
	return time.Parse(layout, value)
}
