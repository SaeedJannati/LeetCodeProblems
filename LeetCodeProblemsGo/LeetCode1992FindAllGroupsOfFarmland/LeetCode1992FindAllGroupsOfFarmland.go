package LeetCode1992FindAllGroupsOfFarmland

func findFarmland(land [][]int) [][]int {
	result := [][]int{}
	height := len(land)
	width := len(land[0])
	directions := [][]int{{1, 0}, {0, 1}}
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			if land[i][j] != 1 {
				continue
			}
			land[i][j] = 2
			result = append(result, []int{i, j, i, j})
			dfs(land, directions, result[len(result)-1], height, width, i, j)
		}
	}
	return result
}
func dfs(land [][]int, directions [][]int, coords []int, height, width, row, col int) {
	newRow, newCol := row, col
	for _, direction := range directions {
		newRow = row + direction[0]
		if newRow >= height {
			continue
		}
		newCol = col + direction[1]
		if newCol >= width {
			continue
		}
		if land[newRow][newCol] != 1 {
			continue
		}
		if newRow >= coords[2] && newCol >= coords[3] {
			coords[2] = newRow
			coords[3] = newCol
		}
		land[newRow][newCol] = 2
		dfs(land, directions, coords, height, width, newRow, newCol)
	}
}
