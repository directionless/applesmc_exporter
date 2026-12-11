package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/directionless/applesmc_exporter/pkg/smc"
)

// sampleKeys reads keys every interval and writes a TSV: a header of "ms"
// and the key names, then one row per round, the round's start in unix
// milliseconds and each key's decoded value, or NA when the read failed.
// With no keys it samples every key whose type decodes. It stops after
// count rounds (0: until ctx is done).
//
// Each key's type comes from one full read at the start, so a key is
// read as the type it had then. On Linux this moves key_at_index like any
// reader: stop the exporter first, or its reads and these will collide
// (shown as NA here, left out of the scrape there).
func sampleKeys(ctx context.Context, r *smc.Reader, keys []string, every time.Duration, count int, w io.Writer) error {
	types := map[string]string{}
	var decodable []string
	err := r.Dump(func(e smc.Entry) {
		if e.Err != nil {
			return
		}
		types[e.Name] = e.Type
		if _, err := smc.Decode(e.Type, e.Data); err == nil {
			decodable = append(decodable, e.Name)
		}
	})
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		keys = decodable
	}
	var missing []string
	for _, k := range keys {
		if _, ok := types[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no such key: %s", strings.Join(missing, " "))
	}

	bw := bufio.NewWriter(w)
	fmt.Fprintf(bw, "ms\t%s\n", strings.Join(keys, "\t"))
	if err := bw.Flush(); err != nil {
		return err
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for n := 0; count == 0 || n < count; n++ {
		if n > 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-tick.C:
			}
		}
		fmt.Fprint(bw, time.Now().UnixMilli())
		for _, k := range keys {
			v, err := r.Read(k, types[k])
			if err != nil {
				fmt.Fprint(bw, "\tNA")
				continue
			}
			fmt.Fprintf(bw, "\t%s", strconv.FormatFloat(v, 'g', 6, 64))
		}
		fmt.Fprintln(bw)
		if err := bw.Flush(); err != nil { // a row at a time: the file is read while it grows
			return err
		}
	}
	return nil
}
