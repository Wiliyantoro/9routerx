package executor

import (
	"io"

	"github.com/yanstd888/9routerx/internal/constants"
)

// cappedStream bounds how many bytes one upstream response stream may deliver
// to a scanner lane (EX-02). The per-line scanner cap alone lets a peer that
// keeps sending lines grow memory without bound; the total cap matches the
// upstream body ceiling the non-streaming paths already enforce.
func cappedStream(r io.Reader) io.Reader {
	return io.LimitReader(r, constants.MaxUpstreamBodyBytes)
}
