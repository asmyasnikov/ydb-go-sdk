package query_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/ydb-platform/ydb-go-sdk/v3/internal/query/options"
	"github.com/ydb-platform/ydb-go-sdk/v3/query"
)

func TestIsolation(t *testing.T) {
	for _, tt := range []struct {
		isolation query.Isolation
		mode      query.TransactionOption
	}{
		{query.SerializableRW, query.WithSerializableReadWrite()},
		{query.StrictSerializableRW, query.WithStrictSerializableReadWrite()},
		{query.SnapshotRO, query.WithSnapshotReadOnly()},
		{query.SnapshotRW, query.WithSnapshotReadWrite()},
		{query.OnlineRO, query.WithOnlineReadOnly()},
		{query.OnlineROWithInconsistentReads, query.WithOnlineReadOnly(query.WithInconsistentReads())},
		{query.StaleRO, query.WithStaleReadOnly()},
	} {
		settings := query.TxSettings(tt.mode)
		control := query.TxControl(query.BeginTx(settings...), query.CommitTx())
		execute := options.ExecuteSettings(tt.isolation)
		require.True(t, execute.UserProvidedTxControl())
		require.True(t, proto.Equal(
			control.ToYdbQueryTransactionControl(), execute.TxControl().ToYdbQueryTransactionControl(),
		), "isolation %d", tt.isolation)
		require.Equal(t, settings, tt.isolation.TxSettings())
		require.Equal(t, settings, options.ParseDoTxOpts(nil, tt.isolation).TxSettings())
	}
}

func TestIsolationOptionOrder(t *testing.T) {
	control := query.WithTxControl(query.StaleReadOnlyTxControl())
	settings := query.WithTxSettings(query.TxSettings(query.WithSnapshotReadWrite()))

	first := options.ExecuteSettings(control, query.SnapshotRO)
	require.NotNil(t, first.TxControl().ToYdbQueryTransactionControl().GetBeginTx().GetSnapshotReadOnly())
	second := options.ExecuteSettings(query.SnapshotRO, control)
	require.NotNil(t, second.TxControl().ToYdbQueryTransactionControl().GetBeginTx().GetStaleReadOnly())
	require.Equal(t, query.SnapshotRO.TxSettings(), options.ParseDoTxOpts(nil, settings, query.SnapshotRO).TxSettings())
	require.Equal(t, query.SnapshotRW.TxSettings(), options.ParseDoTxOpts(nil, query.SnapshotRO, settings).TxSettings())
}
