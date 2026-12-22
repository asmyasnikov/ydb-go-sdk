package options

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/ydb-platform/ydb-go-sdk/v3/internal/tx"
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

func TestIsolationConflict(t *testing.T) {
	control := WithTxControl(tx.NewControl(tx.WithTxID("active")))
	require.False(t, ExecuteSettings(control).HasIsolation())
	require.False(t, ExecuteSettings(SnapshotRO).HasIsolationConflict())
	require.True(t, ExecuteSettings(control, SnapshotRO).HasIsolationConflict())
	require.True(t, ExecuteSettings(SnapshotRO, control).HasIsolationConflict())
	require.True(t, ParseDoTxOpts(nil, SnapshotRO, WithTxSettings(nil)).HasIsolationConflict())
}
