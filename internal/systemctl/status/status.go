package status

type ActiveState string

const (
	Active       ActiveState = "active"
	Inactive     ActiveState = "inactive"
	Activating   ActiveState = "activating"
	Deactivating ActiveState = "deactivating"
	Failed       ActiveState = "failed"
)

type SubState string

const (
	Running SubState = "running"
	Exited  SubState = "exited"
	Dead    SubState = "dead"
)

type Status struct {
	ActiveState   ActiveState
	SubState      SubState
	LoadState     string
	UnitFileState string
	Result        string
	MainPid       int
}
