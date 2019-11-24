package internal

const (
	// DomainRegistration const
	DomainRegistration = iota
	// DomainExpiry const
	DomainExpiry
	// DomianUpdate const
	DomianUpdate
)

// TaskTypes names
var TaskTypes = map[int]string{
	DomainRegistration: "DomainRegistration",
	DomainExpiry:       "DomainExpiry",
	DomianUpdate:       "DomianUpdate",
}
