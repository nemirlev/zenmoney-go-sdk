package syncer

import "bytes"

// ConflictError reports an unresolved pending edit. Local and Remote
// contain private data. A nil Data field denotes a permanent deletion and
// Changed holds its stamp. Pull rolls back the entire diff on conflict.
type ConflictError struct {
	Key    Key
	Local  Record
	Remote Record
}

func (e *ConflictError) Error() string {
	return "syncer: pending edit conflicts with remote version"
}

func applyRemote(tx Tx, key Key, remote Record) error {
	local, found, err := tx.Get(key)
	if err != nil {
		return err
	}
	if found && local.Pending {
		switch {
		case local.Changed <= 0 || remote.Changed <= 0 || local.Changed == remote.Changed:
			if bytes.Equal(local.Data, remote.Data) {
				return nil
			}
			return &ConflictError{Key: key, Local: local, Remote: remote}
		case local.Changed > remote.Changed:
			return nil
		}
	}
	if remote.Data == nil {
		return tx.Delete(key)
	}
	return tx.Put(key, remote)
}
