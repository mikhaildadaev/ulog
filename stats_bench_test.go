// ULOG (Universal Logger Observability Gateway)
// Copyright (C) 2026 Mikhail Dadaev
//
// SPDX-License-Identifier: AGPL-3.0-only
//
// This program is dual-licensed: you may redistribute it and/or modify
// it under the terms of the GNU Affero General Public License, version 3
// only, as published by the Free Software Foundation, or obtain a separate
// commercial license — see the LICENSE and README files for details.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package ulog

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func Benchmark_Stats_Handler(b *testing.B) {
	m := NewStats()
	m.sentTotal.Store(12345)
	handler := StatsHandler(m)
	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	b.ReportAllocs()
	for b.Loop() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}
func Benchmark_Stats_Snapshot(b *testing.B) {
	m := NewStats()
	m.sentTotal.Store(12345)
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Snapshot()
	}
}
func Benchmark_Stats_Snapshot_Parallel(b *testing.B) {
	m := NewStats()
	m.sentTotal.Store(12345)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = m.Snapshot()
		}
	})
}
func Benchmark_Stats_Write(b *testing.B) {
	m := NewStats()
	m.sentTotal.Store(12345)
	m.failedTotal.Store(67)
	m.circuitState.Store(1)
	b.ReportAllocs()
	for b.Loop() {
		var sb strings.Builder
		m.Write(&sb)
	}
}
func Benchmark_Stats_Write_Discard(b *testing.B) {
	m := NewStats()
	m.sentTotal.Store(12345)
	b.ReportAllocs()
	for b.Loop() {
		m.Write(io.Discard)
	}
}
