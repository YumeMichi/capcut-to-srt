package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type Draft struct {
	ExtraInfo struct {
		SubtitleFragmentInfoList []Fragment `json:"subtitle_fragment_info_list"`
	} `json:"extra_info"`
}

type Fragment struct {
	StartTime         int64  `json:"start_time"`
	EndTime           int64  `json:"end_time"`
	SubtitleCacheInfo string `json:"subtitle_cache_info"`
}

type CacheInfo struct {
	SentenceList []Sentence `json:"sentence_list"`
}

type Sentence struct {
	Text string `json:"text"`
}

func formatTime(us int64) string {
	if us < 0 {
		us = 0
	}

	ms := us / 1000
	h := ms / 3600000
	m := (ms % 3600000) / 60000
	s := (ms % 60000) / 1000
	msPart := ms % 1000

	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, msPart)
}

func mergeSentenceText(sentences []Sentence) string {
	var b strings.Builder

	for _, sentence := range sentences {
		text := strings.TrimSpace(sentence.Text)
		if text == "" {
			continue
		}
		b.WriteString(text)
	}

	return b.String()
}

func writeSRT(draft Draft, w *bufio.Writer, verbose bool) (count int, invalidCacheCount int, err error) {
	index := 1

	for _, frag := range draft.ExtraInfo.SubtitleFragmentInfoList {
		if frag.SubtitleCacheInfo == "" {
			continue
		}

		if frag.EndTime < frag.StartTime {
			continue
		}

		var cache CacheInfo
		if unmarshalErr := json.Unmarshal([]byte(frag.SubtitleCacheInfo), &cache); unmarshalErr != nil {
			invalidCacheCount++
			continue
		}

		text := mergeSentenceText(cache.SentenceList)
		if text == "" {
			continue
		}

		if _, err = fmt.Fprintf(w, "%d\n%s --> %s\n%s\n\n", index, formatTime(frag.StartTime), formatTime(frag.EndTime), text); err != nil {
			return count, invalidCacheCount, err
		}

		if verbose {
			log.Printf("[%d] %d -> %d | %s", index, frag.StartTime, frag.EndTime, text)
		}

		index++
		count++
	}

	return count, invalidCacheCount, nil
}

func main() {
	input := flag.String("i", "draft_content.json", "输入剪映草稿 JSON 文件路径")
	output := flag.String("o", "output.srt", "输出 SRT 文件路径")
	verbose := flag.Bool("v", false, "输出每条字幕的处理日志")
	flag.Parse()

	data, err := os.ReadFile(*input)
	if err != nil {
		log.Fatalf("读取输入文件失败 (%s): %v", *input, err)
	}

	var draft Draft
	if err := json.Unmarshal(data, &draft); err != nil {
		log.Fatalf("解析 JSON 失败 (%s): %v", *input, err)
	}

	file, err := os.Create(*output)
	if err != nil {
		log.Fatalf("创建输出文件失败 (%s): %v", *output, err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	count, invalidCacheCount, err := writeSRT(draft, writer, *verbose)
	if err != nil {
		log.Fatalf("写入 SRT 失败 (%s): %v", *output, err)
	}

	if err := writer.Flush(); err != nil {
		log.Fatalf("刷新输出缓冲失败 (%s): %v", *output, err)
	}

	log.Printf("SRT 生成完成: %s (条目=%d, 无效subtitle_cache_info=%d)", *output, count, invalidCacheCount)
}
