package scheduler

// MethodContributor 只注册可调用方法。
// App 注入 Contributor；何时执行这些方法由 scheduled_tasks 决定。
type MethodContributor interface {
	RegisterMethods(reg MethodRegistrar) error
}

// ApplyMethodContributors 按序注册各领域方法。
func ApplyMethodContributors(reg MethodRegistrar, contributors ...MethodContributor) error {
	for _, c := range contributors {
		if c == nil {
			continue
		}
		if err := c.RegisterMethods(reg); err != nil {
			return err
		}
	}
	return nil
}
