package lib

var effortBySize = map[string]string{
	"XS": "Low",
	"S":  "Low",
	"M":  "Medium",
	"L":  "High",
	"?":  "",
	"":   "",
}

func EffortForSize(size string) (effort string, ok bool) {
	effort, ok = effortBySize[size]
	return effort, ok
}
