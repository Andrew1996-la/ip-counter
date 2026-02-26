package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type LogEntry struct {
	Ip string
}

func main() {
	// создать файл result.txt
	resFile, err := os.OpenFile("result.txt", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0755)
	defer resFile.Close()
	if err != nil && os.IsNotExist(err) {
		log.Fatal(err)
	}

	// открыть файл access.log
	logFile, err := os.OpenFile("access.log", os.O_RDONLY, 0755)
	defer resFile.Close()
	if err != nil && os.IsNotExist(err) {
		log.Fatal(err)
	}

	// переменная для информации о частоте использования ip
	ipCount := make(map[string]int)

	// прочитать его построчно и записать каждый iP сколько раз встречался в переменную
	scanner := bufio.NewScanner(logFile)
	lenNum := 1
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var logEntry LogEntry
		err = json.Unmarshal([]byte(scanner.Text()), &logEntry)
		if err != nil {
			log.Fatal(err)
		}
		ipCount[logEntry.Ip]++

		lenNum++
	}

	// записать результат в result.txt
	for ip, count := range ipCount {
		info := fmt.Sprintf("IP адрес %s зафиксирован %d раз\n", ip, count)
		_, err := resFile.WriteString(info)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("Чтениел логов выполнено")
}
