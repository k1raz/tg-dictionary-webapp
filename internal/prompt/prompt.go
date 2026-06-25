package prompt

type Format string

const (
	FormatText Format = ""
	FormatJSON Format = "json"
)

type Instance struct {
	Name   string
	Text   string
	Format Format
}
