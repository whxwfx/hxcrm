package task

import "github.com/robfig/cron/v3"

var scheduleParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

func parseSchedule(expr string) (cron.Schedule, error) {
	return scheduleParser.Parse(expr)
}

// ValidateSchedule 使用与运行时一致的解析器，在持久化之前校验表达式。
func ValidateSchedule(expr string) error {
	_, err := parseSchedule(expr)
	return err
}
