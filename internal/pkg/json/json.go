package json

// CollectRawJSONRows объединяет сырые JSON-строки из курсора БД ([][]byte, где каждый элемент — это JSON-массив с одним объектом)
// в единый JSON-массив, удаляя обрамляющие скобки каждого элемента.
func CollectRawJSONRows(rows [][]byte) []byte {
	var result []byte
	result = append(result, '[')
	for i, row := range rows {
		if i > 0 {
			result = append(result, ',')
		}
		// Убираем обрамляющие квадратные скобки у каждого JSON-массива
		result = append(result, row[1:len(row)-1]...)
	}
	result = append(result, ']')
	return result
}
