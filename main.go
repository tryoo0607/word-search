package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type LineInfo struct {
	lineNo int
	line   string
}

type FindInfo struct {
	filename string
	lines    []LineInfo
}

func GetInfoFromArgs() (string, []string, error) {
	args := os.Args

	if len(args) < 3 {
		return "", nil, fmt.Errorf("사용법: <프로그램> <word> <path1> [path2 ...]")
	}

	// cmd := args[0 ]
	word := args[1]
	paths := args[2:]

	return word, paths, nil
}

func GetFileList(path string) ([]string, error) {

	return filepath.Glob(path)
}

func FilterDuplicateFile(fileList []string) []string {

	fileNameSet := make(map[string]struct{})

	for _, file := range fileList {
		fileNameSet[file] = struct{}{}
	}

	// map -> slice 변환
	// make([]T, len, cap) => len == 현재 길이 : 0부터 시작 / cap == 최대 길이 : fileNameSet 크기만큼
	uniqueList := make([]string, 0, len(fileNameSet))

	for name := range fileNameSet {
		uniqueList = append(uniqueList, name)
	}

	sort.Strings(uniqueList)

	return uniqueList
}

func SearchWord(file *os.File, word string) FindInfo {
	scanner := bufio.NewScanner(file)

	// scanner 기본 사이즈 64kb -> 버퍼 처리
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	findInfo := FindInfo{filename: file.Name(), lines: []LineInfo{}}
	lineNo := 1

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, word) {
			findInfo.lines = append(findInfo.lines, LineInfo{lineNo, line})
		}
		lineNo++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Println("스캔 과정에서 오류가 발생했습니다.")
	}

	return findInfo
}

func PrintFile(findInfos []FindInfo) {

	if len(findInfos) == 0 {
		fmt.Println("일치하는 결과가 없습니다.")
	}

	for _, findInfo := range findInfos {

		if len(findInfo.lines) == 0 {
			continue
		}

		fmt.Println(findInfo.filename)

		fmt.Println("-------------------------------------")

		for _, lineInfo := range findInfo.lines {
			fmt.Println("\t", lineInfo.lineNo, "\t", lineInfo.line)
		}

		fmt.Println("-------------------------------------")
	}
}

func main() {
	word, paths, argsErr := GetInfoFromArgs()

	if argsErr != nil {
		fmt.Fprintln(os.Stderr, argsErr, "인자를 가져오는 과정에서 오류가 발생했습니다.")

		os.Exit(2) // ← 바로 종료
	}

	fileList := []string{}
	findInfos := []FindInfo{}

	for _, path := range paths {
		list, fileListErr := GetFileList(path)

		if fileListErr != nil {
			fmt.Fprintln(os.Stderr, fileListErr, "파일 목록을 가져오는 과정에서 오류가 발생했습니다. ")
			continue
		}

		fileList = append(fileList, list...)
	}

	fileList = FilterDuplicateFile(fileList)

	for _, filename := range fileList {
		file, fileErr := os.Open(filename)

		if fileErr != nil {
			fmt.Fprintln(os.Stderr, fileErr, "해당 파일을 읽어오는 과정에서 오류가 발생했습니다. ", filename)
			continue
		}

		findInfo := SearchWord(file, word)
		findInfos = append(findInfos, findInfo)

		// for문 안에서 defer 사용하면 for문이 끝나고 닫히기 때문에 사용 X
		file.Close()
	}

	PrintFile(findInfos)
}
