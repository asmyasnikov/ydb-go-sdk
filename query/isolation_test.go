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
		require.True(t, execute.HasIsolation())
		require.True(t, proto.Equal(
			control.ToYdbQueryTransactionControl(), execute.TxControl().ToYdbQueryTransactionControl(),
		), "isolation %d", tt.isolation)
		require.Equal(t, settings, tt.isolation.TxSettings())
		require.Equal(t, settings, options.ParseDoTxOpts(nil, tt.isolation).TxSettings())
	}
}

func TestIsolationWithCommit(t *testing.T) {
	for _, opts := range [][]query.ExecuteOption{
		{query.SnapshotRO, query.WithCommit()},
		{query.WithCommit(), query.SnapshotRO},
	} {
		settings := options.ExecuteSettings(opts...)
		require.False(t, settings.HasIsolationConflict())
		control := settings.TxControl().ToYdbQueryTransactionControl()
		require.NotNil(t, control.GetBeginTx().GetSnapshotReadOnly())
		require.True(t, control.GetCommitTx())
	}
}
