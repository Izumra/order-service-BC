package dto

type PanelStats struct {
	YesterdaySum        int32
	DayIncome           int32
	DaySales            int32
	DayClients          int32
	WeekIncome          int32
	MonthIncome         int32
	FullIncome          int64
	SumSalesPerMonthDay map[string]int32
	LastOrders          []*FullDataOrder
	TotalOrders         int64
	TotalWaiting        int32
	TotalSuccess        int64
}
