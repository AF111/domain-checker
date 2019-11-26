package enums

const (
	// DcExpiry Domain command
	DcExpiry = iota
	// DcRegistration Domain command
	DcRegistration
	// DcUpdate Domain command
	DcUpdate
	// DcH Help Command Alias
	DcH
	// DcHelp Help Command
	DcHelp
)

// CommandNames map
var CommandNames = map[int]string{
	DcH:            "h",
	DcHelp:         "help",
	DcExpiry:       "expiry",
	DcRegistration: "registration",
	DcUpdate:       "update",
}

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
