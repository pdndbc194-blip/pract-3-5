package main

import (
	"fmt"
)

// Matrix структура для представления матрицы
type Matrix struct {
	data [][]int
	rows int
	cols int
}

// Функции для создания матриц

// createMatrix создает новую матрицу заданного размера
func createMatrix(rows, cols int) Matrix {
	data := make([][]int, rows)
	for i := range data {
		data[i] = make([]int, cols)
	}
	return Matrix{data: data, rows: rows, cols: cols}
}

// inputMatrix запрашивает у пользователя ввод матрицы
func inputMatrix(rows, cols int) Matrix {
	matrix := createMatrix(rows, cols)
	fmt.Printf("Введите матрицу %dx%d:\n", rows, cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("Элемент [%d][%d]: ", i+1, j+1)
			fmt.Scan(&matrix.data[i][j])
		}
	}
	return matrix
}

// printMatrix выводит матрицу на экран
func printMatrix(matrix Matrix) {
	fmt.Println("Матрица:")
	for i := 0; i < matrix.rows; i++ {
		for j := 0; j < matrix.cols; j++ {
			fmt.Printf("%d\t", matrix.data[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}

// Основные операции с матрицами

// addMatrices складывает две матрицы
func addMatrices(a, b Matrix) (Matrix, error) {
	if a.rows != b.rows || a.cols != b.cols {
		return Matrix{}, fmt.Errorf("матрицы должны быть одного размера для сложения")
	}

	result := createMatrix(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] + b.data[i][j]
		}
	}
	return result, nil
}

// multiplyMatrixByScalar умножает матрицу на число
func multiplyMatrixByScalar(matrix Matrix, scalar int) Matrix {
	result := createMatrix(matrix.rows, matrix.cols)
	for i := 0; i < matrix.rows; i++ {
		for j := 0; j < matrix.cols; j++ {
			result.data[i][j] = matrix.data[i][j] * scalar
		}
	}
	return result
}

// multiplyMatrices умножает две матрицы друг на друга
func multiplyMatrices(a, b Matrix) (Matrix, error) {
	if a.cols != b.rows {
		return Matrix{}, fmt.Errorf("количество столбцов первой матрицы должно равняться количеству строк второй матрицы")
	}

	result := createMatrix(a.rows, b.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < b.cols; j++ {
			for k := 0; k < a.cols; k++ {
				result.data[i][j] += a.data[i][k] * b.data[k][j]
			}
		}
	}
	return result, nil
}

// Вспомогательные функции

// displayMenu отображает меню операций
func displayMenu() {
	fmt.Println("\n=== КАЛЬКУЛЯТОР МАТРИЦ ===")
	fmt.Println("1. Сложение матриц")
	fmt.Println("2. Умножение матрицы на число")
	fmt.Println("3. Умножение матриц")
	fmt.Println("4. Выход")
	fmt.Print("Выберите операцию: ")
}

// getMatrixSize запрашивает у пользователя размер матрицы
func getMatrixSize() (int, int) {
	var rows, cols int
	fmt.Print("Введите количество строк: ")
	fmt.Scan(&rows)
	fmt.Print("Введите количество столбцов: ")
	fmt.Scan(&cols)
	return rows, cols
}

// Основная функция

func main() {
	for {
		displayMenu()

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1: // Сложение матриц
			fmt.Println("\n--- Сложение матриц ---")
			fmt.Println("Первая матрица:")
			rows, cols := getMatrixSize()
			matrix1 := inputMatrix(rows, cols)

			fmt.Println("Вторая матрица:")
			matrix2 := inputMatrix(rows, cols)

			result, err := addMatrices(matrix1, matrix2)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				fmt.Println("\nРезультат сложения:")
				printMatrix(matrix1)
				fmt.Println("+")
				printMatrix(matrix2)
				fmt.Println("=")
				printMatrix(result)
			}

		case 2: // Умножение матрицы на число
			fmt.Println("\n--- Умножение матрицы на число ---")
			rows, cols := getMatrixSize()
			matrix := inputMatrix(rows, cols)

			var scalar int
			fmt.Print("Введите число для умножения: ")
			fmt.Scan(&scalar)

			result := multiplyMatrixByScalar(matrix, scalar)

			fmt.Println("\nРезультат умножения на число:")
			printMatrix(matrix)
			fmt.Printf("* %d =\n", scalar)
			printMatrix(result)

		case 3: // Умножение матриц
			fmt.Println("\n--- Умножение матриц ---")
			fmt.Println("Первая матрица:")
			rows1, cols1 := getMatrixSize()
			matrix1 := inputMatrix(rows1, cols1)

			fmt.Println("Вторая матрица:")
			rows2, cols2 := getMatrixSize()
			matrix2 := inputMatrix(rows2, cols2)

			result, err := multiplyMatrices(matrix1, matrix2)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				fmt.Println("\nРезультат умножения:")
				printMatrix(matrix1)
				fmt.Println("*")
				printMatrix(matrix2)
				fmt.Println("=")
				printMatrix(result)
			}

		case 4: // Выход
			fmt.Println("Выход из программы...")
			return

		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}
