package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// isVenv проверяет, является ли папка виртуальным окружением Python.
func isVenv(folderPath string) bool {
	pyvenvCfg := filepath.Join(folderPath, "pyvenv.cfg")
	_, errCfg := os.Stat(pyvenvCfg)

	// Проверяем существование pyvenv.cfg
	if errCfg != nil {
		return false
	}

	// Проверяем наличие bin или Scripts
	binDir := filepath.Join(folderPath, "bin")         // Linux/Mac
	scriptsDir := filepath.Join(folderPath, "Scripts") // Windows

	_, errBin := os.Stat(binDir)
	_, errScripts := os.Stat(scriptsDir)

	return errBin == nil || errScripts == nil
}

func main() {
	outputFile := "output_87346.txt"
	if len(os.Args) >= 2 {
		outputFile = os.Args[1]
	} else {
		fmt.Printf("Using default output file: %s\n", outputFile)
	}

	// Инициализация парсера .gitignore
	gitIgnoreParser, err := ignore.CompileIgnoreFile(".gitignore")
	if err != nil && !os.IsNotExist(err) {
		fmt.Printf("Error reading .gitignore: %v\n", err)
		os.Exit(1)
	}
	// Если файла .gitignore нет, создаем пустой парсер, чтобы избежать ошибок (panic)
	if gitIgnoreParser == nil {
		gitIgnoreParser = ignore.CompileIgnoreLines()
	}

	var dirTree []string

	// Вспомогательная функция проверки: нужно ли игнорировать файл/папку
	shouldIgnore := func(path string, info os.FileInfo) bool {
		slashPath := filepath.ToSlash(strings.TrimPrefix(path, "./"))

		// Всегда пропускаем .git и лишние для разработки директории/файлы
		if info.IsDir() && (info.Name() == ".git") {
			return true
		}
		if !info.IsDir() && (slashPath == "Cargo.lock" || slashPath == "LICENSE") {
			return true
		}
		// Пропускаем виртуальные окружения
		if info.IsDir() && isVenv(path) {
			return true
		}
		// Пропускаем кэш питона
		if info.IsDir() && info.Name() == "__pycache__" {
			return true
		}
		// Пропускаем выходные файлы и исполняемые файлы программы
		if path == outputFile || strings.HasSuffix(path, "catall.exe") || strings.HasSuffix(path, "cutalltexts.exe") {
			return true
		}
		// Всегда включаем apply.py и apply.bat из корня проекта
		if !info.IsDir() && (slashPath == "apply.py" || slashPath == "apply.bat") {
			return false
		}
		// Проверяем через библиотеку gitignore
		if gitIgnoreParser.MatchesPath(slashPath) {
			return true
		}
		return false
	}

	// 1-й проход: сбор структуры директорий
	err = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Пропускаем файлы, к которым нет доступа
		}

		if shouldIgnore(path, info) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		dirTree = append(dirTree, path)
		return nil
	})

	if err != nil {
		fmt.Printf("Error walking directory: %v\n", err)
		os.Exit(1)
	}

	// Создаем выходной файл
	file, err := os.Create(outputFile)
	if err != nil {
		fmt.Printf("Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	// Записываем структуру директорий в начало файла
	_, err = writer.WriteString("DIRECTORY TREE:\n")
	if err != nil {
		fmt.Printf("Error writing directory tree: %v\n", err)
		os.Exit(1)
	}

	for _, path := range dirTree {
		_, err = writer.WriteString(path + "\n")
		if err != nil {
			fmt.Printf("Error writing directory tree: %v\n", err)
			os.Exit(1)
		}
	}

	_, err = writer.WriteString("\n" + strings.Repeat("=", 80) + "\n")
	if err != nil {
		fmt.Printf("Error writing separator: %v\n", err)
		os.Exit(1)
	}

	// 2-й проход: рекурсивный обход и чтение файлов
	err = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Пропускаем файлы, к которым нет доступа
		}

		if shouldIgnore(path, info) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Пропускаем директории (их мы уже записали в дереве, теперь нужны только файлы)
		if info.IsDir() {
			return nil
		}

		// Проверяем, является ли файл бинарным
		isBinary, err := isBinaryFile(path)
		if err != nil {
			fmt.Printf("Error checking file: %s - %v\n", path, err)
			return nil
		}

		size := info.Size()
		if isBinary {
			// Для бинарных файлов пишем только заголовок, без содержимого
			_, err = writer.WriteString(fmt.Sprintf("\n=== FILE: %s | SIZE: %d bytes | [BINARY FILE SKIPPED] ===\n", path, size))
			if err != nil {
				return err
			}
			fmt.Printf("Skipped binary file: %s\n", path)
		} else {
			// Для текстовых файлов читаем и записываем содержимое
			content, err := readFileAsText(path)
			if err != nil {
				// Если не удалось прочитать как текст, хотя файл прошел проверку на бинарность
				_, err = writer.WriteString(fmt.Sprintf("\n=== FILE: %s | SIZE: %d bytes | [FAILED TO READ AS TEXT] ===\n", path, size))
				if err != nil {
					return err
				}
				fmt.Printf("Failed to read as text: %s\n", path)
				return nil
			}

			// Записываем заголовок файла
			_, err = writer.WriteString(fmt.Sprintf("\n=== FILE: %s | SIZE: %d bytes ===\n", path, size))
			if err != nil {
				return err
			}

			// Записываем содержимое файла
			_, err = writer.WriteString(content)
			if err != nil {
				return err
			}

			// Записываем футер файла
			_, err = writer.WriteString(fmt.Sprintf("\n=== END OF FILE: %s ===\n", path))
			if err != nil {
				return err
			}

			fmt.Printf("Processed: %s\n", path)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nAll files have been processed and combined into %s\n", outputFile)
}

// isBinaryFile проверяет, является ли файл бинарным (ищет null-байты и непечатные символы)
func isBinaryFile(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	// Читаем первую часть файла для анализа
	buf := make([]byte, 1024)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return false, err
	}

	// Ищем null-байты
	for _, b := range buf[:n] {
		if b == 0 { // Null-байт верный признак бинарного файла
			return true, nil
		}
	}

	// Дополнительная проверка: считаем процент непечатных символов
	nonPrintableCount := 0
	for _, b := range buf[:n] {
		if b < 32 && b != '\n' && b != '\r' && b != '\t' && b != '\b' && b != '\f' && b != 27 { // ESC character
			nonPrintableCount++
		}
	}

	// Если больше 30% символов непечатные, считаем файл бинарным
	if float64(nonPrintableCount)/float64(n) > 0.30 {
		return true, nil
	}

	return false, nil
}

// readFileAsText читает файл как текст
func readFileAsText(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
