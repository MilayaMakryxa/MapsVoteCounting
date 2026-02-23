package readfiles

import (
	"bufio"
	"os"
)

func ReadFiles(fileName string) (data []string, err error) {
	// Создаем врмененую переменную в которой открывается
	file, err := os.Open(fileName)
	// Проверка на ошибки при открытии файла
	if err != nil {
		return nil, err
	}
	// Создаем новый объект для сканера
	scan := bufio.NewScanner(file)
	// Считываем каждую строку с файла и добавляем ее как сегменты к общему массиву данных
	for scan.Scan() {
		lines := scan.Text()
		data = append(data, lines)
	}
	// Закрытие файла при возникновении ошибки
	err = file.Close()
	// Вернуть ошибку при закрытии файла
	if err != nil {
		return nil, err
	}
	// Проверка на ошибки сканирования файла
	if scan.Err() != nil {
		return nil, scan.Err()
	}
	return data, err
}
