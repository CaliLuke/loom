package pulse

import (
	"bytes"
	"errors"
	"log"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStdLoggerFieldsAndLiteralMessages(t *testing.T) {
	var buf bytes.Buffer
	root := StdLogger(log.New(&buf, "", 0))
	l := root.WithPrefix("pool", "100%").WithPrefix("node", "alpha")
	l.Debug("hidden")
	l.EnableDebug()
	l.Debug("50% ready")
	l.Info("work %s", "jobs", 3)
	l.Error(errors.New("load 5%"), "retry", true)
	root.Info("done")
	require.Equal(t, "[DEBUG] pool=100% node=alpha 50% ready\n"+
		"[INFO] pool=100% node=alpha work %s jobs=3\n"+
		"[ERROR] pool=100% node=alpha load 5% retry=true\n"+
		"[INFO] done\n", buf.String())
}
