package enums

type FileStatus int 

const (
	Unknown FileStatus = iota
	Pending
	Updated
)