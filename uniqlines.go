package main

import (
	"bufio"
	"io"
	"strings"
)

// Unique 去掉重复行，保持首次出现顺序。
// 这是最常见的需求：日志去重、删掉重复的 import 行，顺序不能乱。
func Unique(lines []string) []string {
	seen := make(map[string]bool, len(lines))
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	return out
}

// UniqueReader 从 reader 逐行读，边读边去重，省内存。
func UniqueReader(r io.Reader, w io.Writer) error {
	seen := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	for sc.Scan() {
		l := sc.Text()
		if seen[l] {
			continue
		}
		seen[l] = true
		if _, err := bw.WriteString(l + "\n"); err != nil {
			return err
		}
	}
	return sc.Err()
}

// CountDups 统计每行出现了几次，返回 map。
func CountDups(lines []string) map[string]int {
	m := map[string]int{}
	for _, l := range lines {
		m[l]++
	}
	return m
}

// keepEmpty 决定是否把空行也算进去重。默认空行也去重，
// 但有些人想保留空行当段落分隔，所以留个开关。
func UniqueKeepEmpty(lines []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if l == "" {
			out = append(out, l)
			continue
		}
		if seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	return out
}

// SplitLines 把一段文本按 \n 切成行，去掉末尾可能的 \r。
func SplitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n")
}
