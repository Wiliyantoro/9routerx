// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

// sqlChunkSize bounds one IN (...) list. modernc.org/sqlite compiles SQLite
// with a finite MAX_VARIABLE_NUMBER, so a big id slice can outgrow one
// statement; 500 keeps every batch small and matches the billing lookup.
const sqlChunkSize = 500

// chunkIDs splits ids into consecutive slices of at most sqlChunkSize entries.
func chunkIDs(ids []string) [][]string {
	if len(ids) == 0 {
		return nil
	}
	chunks := make([][]string, 0, (len(ids)+sqlChunkSize-1)/sqlChunkSize)
	for len(ids) > sqlChunkSize {
		chunks = append(chunks, ids[:sqlChunkSize])
		ids = ids[sqlChunkSize:]
	}
	return append(chunks, ids)
}
