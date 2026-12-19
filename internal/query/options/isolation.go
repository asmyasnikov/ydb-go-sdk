package options

import "github.com/ydb-platform/ydb-go-sdk/v3/internal/tx"

type Isolation int

const (
	SerializableRW Isolation = iota
	StrictSerializableRW
	SnapshotRO
	SnapshotRW
	OnlineRO
	OnlineROWithInconsistentReads
	StaleRO
)

// TxSettings returns the transaction settings for Session.Begin.
func (iso Isolation) TxSettings() tx.Settings {
	switch iso {
	case SerializableRW:
		return tx.NewSettings(tx.WithSerializableReadWrite())
	case StrictSerializableRW:
		return tx.NewSettings(tx.WithStrictSerializableReadWrite())
	case SnapshotRO:
		return tx.NewSettings(tx.WithSnapshotReadOnly())
	case SnapshotRW:
		return tx.NewSettings(tx.WithSnapshotReadWrite())
	case OnlineRO:
		return tx.NewSettings(tx.WithOnlineReadOnly())
	case OnlineROWithInconsistentReads:
		return tx.NewSettings(tx.WithOnlineReadOnly(tx.WithInconsistentReads()))
	case StaleRO:
		return tx.NewSettings(tx.WithStaleReadOnly())
	default:
		panic("unknown transaction isolation")
	}
}

func (iso Isolation) applyExecuteOption(s *executeSettings) {
	WithTxControl(tx.NewControl(tx.BeginTx(iso.TxSettings()...), tx.CommitTx())).applyExecuteOption(s)
}

func (Isolation) thisOptionIsNotForExecuteOnTx() {}

func (iso Isolation) applyDoTxOption(s *doTxSettings) {
	s.txSettings = iso.TxSettings()
}
