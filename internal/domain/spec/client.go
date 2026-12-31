package spec

// ClientMeta describes the caller. It is audit and rate-limit input only, never an identity credential.
type ClientMeta struct {
	IP        string
	UserAgent string
	RequestID string
}
