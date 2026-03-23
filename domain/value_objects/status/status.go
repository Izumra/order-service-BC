package status

type Status byte

const (
	Created  = 0
	Check    = 1
	Rejected = 2
	Approved = 3
)

func (s Status) ToString() string {
	switch s {
	case Created:
		return "created"
	case Check:
		return "check"
	case Rejected:
		return "rejected"
	case Approved:
		return "approved"
	default:
		return "created"
	}
}
