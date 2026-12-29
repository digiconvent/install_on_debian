package status

import (
	"strconv"
	"strings"
)

func Parse(output string) Status {
	values := map[string]string{}
	for line := range strings.SplitSeq(output, "\n") {
		if key, value, found := strings.Cut(line, "="); found {
			values[key] = value
		}
	}
	mainPid, _ := strconv.Atoi(values["MainPID"])
	return Status{
		ActiveState:   ActiveState(values["ActiveState"]),
		SubState:      SubState(values["SubState"]),
		LoadState:     values["LoadState"],
		UnitFileState: values["UnitFileState"],
		Result:        values["Result"],
		MainPid:       mainPid,
	}
}
