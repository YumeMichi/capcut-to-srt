package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
)

type Draft struct {
	Materials struct {
		Texts []Texts `json:"texts"`
	}
	Tracks []Tracks `json:"tracks"`
}

type Texts struct {
	ID            string `json:"id"`
	RecognizeText string `json:"recognize_text"`
	Type          string `json:"type"`
}

type TargetTimerange struct {
	Duration int64 `json:"duration"`
	Start    int64 `json:"start"`
}

type Segments struct {
	MaterialID      string          `json:"material_id"`
	TargetTimerange TargetTimerange `json:"target_timerange"`
}

type Tracks struct {
	Segments []Segments `json:"segments"`
	Type     string     `json:"type"`
}

func formatTime(us int64) string {
	ms := us / 1000
	h := ms / 3600000
	m := (ms % 3600000) / 60000
	s := (ms % 60000) / 1000
	msPart := ms % 1000

	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, msPart)
}

func writeSRT(segments []Segments, textMap map[string]string, w *bufio.Writer, verbose bool, startIndex int) (int, error) {
	index := startIndex
	for _, segment := range segments {
		text, ok := textMap[segment.MaterialID]
		if !ok {
			continue
		}

		startStr := formatTime(segment.TargetTimerange.Start)
		endStr := formatTime(segment.TargetTimerange.Start + segment.TargetTimerange.Duration)

		if _, err := fmt.Fprintf(w, "%d\n%s --> %s\n%s\n\n", index, startStr, endStr, text); err != nil {
			return index, err
		}

		if verbose {
			log.Printf("[%d] %s -> %s | %s", index, startStr, endStr, text)
		}

		index++
	}

	return index, nil
}

func main() {
	input := flag.String("i", "draft_content.json", "输入剪映草稿 JSON 文件路径")
	output := flag.String("o", "output.srt", "输出 SRT 文件路径")
	verbose := flag.Bool("v", false, "输出每条字幕的处理日志")
	flag.Parse()

	inputFile, err := os.Open(*input)
	if err != nil {
		log.Fatalf("读取输入文件失败 (%s): %v", *input, err)
	}
	defer inputFile.Close()

	draft := Draft{}
	if err := json.NewDecoder(inputFile).Decode(&draft); err != nil {
		log.Fatalf("解析 JSON 失败 (%s): %v", *input, err)
	}

	outputFile, err := os.Create(*output)
	if err != nil {
		log.Fatalf("创建输出文件失败 (%s): %v", *output, err)
	}
	defer outputFile.Close()

	textMap := make(map[string]string, len(draft.Materials.Texts))
	for _, text := range draft.Materials.Texts {
		textMap[text.ID] = text.RecognizeText
	}

	writer := bufio.NewWriter(outputFile)
	index := 1

	for _, track := range draft.Tracks {
		if track.Type == "text" {
			index, err = writeSRT(track.Segments, textMap, writer, *verbose, index)
			if err != nil {
				log.Fatalf("写入 SRT 失败 (%s): %v", *output, err)
			}
		}
	}

	if err := writer.Flush(); err != nil {
		log.Fatalf("刷新输出缓冲失败 (%s): %v", *output, err)
	}

	log.Println("SRT 生成完成")
}
