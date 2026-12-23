package litestream

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/superfly/ltx"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// A write whose source fails part way (a snapshot cut short by the app stopping, a disk error) stores nothing.
func TestFailedWriteStoresNothing(t *testing.T) {
	check := func(t *testing.T, fsys *filesystem.System) {
		c := newBucketClient(fsys, "x")
		for i, size := range []int{100, 1 << 20, 20 << 20} { // under and over S3's multipart threshold
			var hdr bytes.Buffer
			enc, err := ltx.NewEncoder(&hdr)
			if err != nil {
				t.Fatal(err)
			}
			txid := ltx.TXID(i + 1)
			if err := enc.EncodeHeader(ltx.Header{Version: ltx.Version, Flags: ltx.HeaderFlagNoChecksum, PageSize: 4096, Commit: 1,
				MinTXID: 1, MaxTXID: txid, Timestamp: time.Now().UnixMilli()}); err != nil {
				t.Fatal(err)
			}
			boom := errors.New("source failed")
			rd := io.MultiReader(&hdr, bytes.NewReader(make([]byte, size)), failingReader{boom})
			if _, err := c.WriteLTXFile(context.Background(), 9, 1, txid, rd); !errors.Is(err, boom) {
				t.Errorf("size %d: err = %v, want the source's", size, err)
			}
		}
		objs, err := fsys.List("x/")
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range objs {
			t.Errorf("stored a cut-off file: %s", fmt.Sprint(o.Key, " ", o.Size))
		}
	}
	t.Run("local", func(t *testing.T) {
		fsys, err := filesystem.NewLocal(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer fsys.Close()
		check(t, fsys)
	})
	t.Run("s3", func(t *testing.T) {
		b := startMinio(t)
		fsys, err := filesystem.NewS3(b.Bucket, b.Region, b.Endpoint, b.AccessKey, b.Secret, true)
		if err != nil {
			t.Fatal(err)
		}
		defer fsys.Close()
		check(t, fsys)
	})
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }
