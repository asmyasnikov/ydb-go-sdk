package options

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestIsolationReuse(t *testing.T) {
	for _, level := range []Isolation{
		SerializableRW, StrictSerializableRW, SnapshotRO, SnapshotRW,
		OnlineRO, OnlineROWithInconsistentReads, StaleRO,
	} {
		settings := ParseDoTxOpts(nil, level).TxSettings()
		expected := settings.ToYdbQuerySettings()
		settings[0] = nil

		execute := ExecuteSettings(level).TxControl().ToYdbQueryTransactionControl()
		require.True(t, proto.Equal(expected, execute.GetBeginTx()), "isolation %d", level)
		next := ParseDoTxOpts(nil, level).TxSettings()
		require.True(t, proto.Equal(expected, next.ToYdbQuerySettings()), "isolation %d", level)
	}
}

func TestUnknownIsolation(t *testing.T) {
	require.PanicsWithValue(t, "unknown transaction isolation", func() {
		Isolation(-1).TxSettings()
	})
}
