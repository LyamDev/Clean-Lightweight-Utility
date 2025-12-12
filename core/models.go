package core

type ClnJSON struct {
	Commands      [][]string `json:"commands"`
	Paths         []string   `json:"paths"`
	FileAgeLimits int        `json:"fileagelimits"`
}

var Files []string
var TotalSize int64
var FileAgeLimits int = 7
var Commands [][]string = [][]string{
	{"apt", "autoclean"},
	{"apt", "autoremove"},
}
var PathList []string = []string{
	"/var/log",
	"/tmp",
	"/var/tmp",
	"~/.cache",
	"~/.local/share/Trash",
}
