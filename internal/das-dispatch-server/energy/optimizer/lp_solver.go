package optimizer

import (
	"math"
)

// LPModel 线性规划模型 (minimize c^T x)
type LPModel struct {
	C       []float64   // 目标函数系数
	Aeq     [][]float64 // 等式约束矩阵
	Beq     []float64   // 等式约束右端
	Aub     [][]float64 // 不等式约束矩阵 (<=)
	Bub     []float64   // 不等式约束右端
	LB      []float64   // 变量下界
	UB      []float64   // 变量上界
}

// LPSolution LP 求解结果
type LPSolution struct {
	X         []float64 // 最优解
	Objective float64   // 最优目标值
	Success   bool      // 是否成功
}

// SolveLP 使用两阶段单纯形法求解线性规划
func SolveLP(model *LPModel) *LPSolution {
	// 将不等式约束转化为等式约束（添加松弛变量）
	totalVars := len(model.C)
	numSlack := len(model.Bub)
	numArtificial := len(model.Beq) + numSlack
	numCols := totalVars + numSlack + numArtificial
	numRows := len(model.Beq) + numSlack

	if numRows == 0 {
		// 无约束，直接取边界最优
		return solveUnconstrained(model)
	}

	// 构建单纯形表
	// Tableau 结构: [A | I | I | b]
	// 其中：原变量 | 松弛变量 | 人工变量 | 右端
	tableau := make([][]float64, numRows+1)
	for i := range tableau {
		tableau[i] = make([]float64, numCols+1)
	}

	// 人工变量标记
	artificialVars := make(map[int]bool)
	basis := make([]int, numRows)

	// 填充等式约束
	for i, beq := range model.Beq {
		// 原变量系数
		for j, a := range model.Aeq[i] {
			tableau[i][j] = a
		}
		// 人工变量
		artIdx := totalVars + numSlack + i
		tableau[i][artIdx] = 1.0
		artificialVars[artIdx] = true
		basis[i] = artIdx
		// 右端
		tableau[i][numCols] = beq
	}

	// 填充不等式约束（转化为等式）
	for i, bub := range model.Bub {
		row := len(model.Beq) + i
		// 原变量系数
		for j, a := range model.Aub[i] {
			tableau[row][j] = a
		}
		// 松弛变量
		slackIdx := totalVars + i
		tableau[row][slackIdx] = 1.0
		// 人工变量
		artIdx := totalVars + numSlack + len(model.Beq) + i
		tableau[row][artIdx] = 1.0
		artificialVars[artIdx] = true
		basis[row] = artIdx
		// 右端
		tableau[row][numCols] = bub
	}

	// 第一阶段：最小化人工变量之和
	// 构建第一阶段目标行
	for i := 0; i < numRows; i++ {
		if artificialVars[basis[i]] {
			for j := 0; j <= numCols; j++ {
				tableau[numRows][j] += tableau[i][j]
			}
		}
	}
	// 第一阶段目标函数系数为 1（最小化和）
	for j := range tableau[numRows] {
		tableau[numRows][j] = -tableau[numRows][j]
	}

	// 执行单纯形迭代（第一阶段）
	if !simplexIterate(tableau, basis, numRows, numCols, artificialVars) {
		return &LPSolution{Success: false}
	}

	// 检查第一阶段最优值是否为 0
	if math.Abs(tableau[numRows][numCols]) > 1e-6 {
		return &LPSolution{Success: false} // 无可行解
	}

	// 移除人工变量，构建第二阶段目标
	phase2Tableau := make([][]float64, numRows+1)
	for i := range phase2Tableau {
		phase2Tableau[i] = make([]float64, totalVars+numSlack+1)
	}
	for i := 0; i < numRows; i++ {
		for j := 0; j < totalVars+numSlack; j++ {
			phase2Tableau[i][j] = tableau[i][j]
		}
		phase2Tableau[i][totalVars+numSlack] = tableau[i][numCols]
	}

	// 第二阶段目标函数
	for j := 0; j < totalVars; j++ {
		phase2Tableau[numRows][j] = -model.C[j]
	}
	for j := totalVars; j <= totalVars+numSlack; j++ {
		phase2Tableau[numRows][j] = 0
	}

	// 用当前基变量调整目标行
	for i := 0; i < numRows; i++ {
		bj := basis[i]
		if bj < totalVars+numSlack && model.C[bj] != 0 {
			coef := model.C[bj]
			for j := 0; j <= totalVars+numSlack; j++ {
				phase2Tableau[numRows][j] -= coef * phase2Tableau[i][j]
			}
		}
	}

	// 执行单纯形迭代（第二阶段）
	if !simplexIterate(phase2Tableau, basis, numRows, totalVars+numSlack, nil) {
		return &LPSolution{Success: false}
	}

	// 提取解
	solution := make([]float64, totalVars)
	for i := 0; i < numRows; i++ {
		if basis[i] < totalVars {
			solution[basis[i]] = phase2Tableau[i][totalVars+numSlack]
		}
	}

	objective := 0.0
	for j, c := range model.C {
		objective += c * solution[j]
	}

	return &LPSolution{
		X:         solution,
		Objective: objective,
		Success:   true,
	}
}

// simplexIterate 单纯形迭代
func simplexIterate(tableau [][]float64, basis []int, numRows, numCols int, artificialVars map[int]bool) bool {
	const eps = 1e-10
	maxIter := numRows * numCols * 10

	for iter := 0; iter < maxIter; iter++ {
		// 找到入基变量（目标行中系数最负的）
		entering := -1
		minCoef := -eps
		for j := 0; j < numCols; j++ {
			if tableau[numRows][j] < minCoef {
				minCoef = tableau[numRows][j]
				entering = j
			}
		}

		if entering == -1 {
			return true // 已达最优
		}

		// 找到出基变量（最小比值检验）
		leaving := -1
		minRatio := math.Inf(1)
		for i := 0; i < numRows; i++ {
			if tableau[i][entering] > eps {
				ratio := tableau[i][numCols] / tableau[i][entering]
				if ratio < minRatio-eps || (math.Abs(ratio-minRatio) < eps && basis[i] > basis[leaving]) {
					minRatio = ratio
					leaving = i
				}
			}
		}

		if leaving == -1 {
			return false // 无界
		}

		// 转轴运算
		pivot := tableau[leaving][entering]
		for j := 0; j <= numCols; j++ {
			tableau[leaving][j] /= pivot
		}

		for i := 0; i <= numRows; i++ {
			if i != leaving {
				factor := tableau[i][entering]
				if math.Abs(factor) > eps {
					for j := 0; j <= numCols; j++ {
						tableau[i][j] -= factor * tableau[leaving][j]
					}
				}
			}
		}

		basis[leaving] = entering
	}

	return false // 迭代次数超限
}

// solveUnconstrained 求解无约束问题（仅变量边界）
func solveUnconstrained(model *LPModel) *LPSolution {
	solution := make([]float64, len(model.C))
	objective := 0.0
	for j, c := range model.C {
		if c > 0 {
			solution[j] = model.LB[j]
		} else {
			solution[j] = model.UB[j]
		}
		objective += c * solution[j]
	}
	return &LPSolution{X: solution, Objective: objective, Success: true}
}
