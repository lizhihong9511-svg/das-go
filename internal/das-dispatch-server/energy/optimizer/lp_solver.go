package optimizer

import (
	"fmt"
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

// constraintType 约束类型
type constraintType int

const (
	leConstraint constraintType = iota // <=
	geConstraint                        // >=
	eqConstraint                        // =
)

// standardizedConstraint 标准化后的约束
type standardizedConstraint struct {
	coeffs []float64
	rhs    float64
	typ    constraintType
}

// SolveLP 使用两阶段单纯形法求解线性规划 (minimize c^T x)
// 正确处理变量边界 LB/UB 和负 RHS 约束
func SolveLP(model *LPModel) *LPSolution {
	n := len(model.C)
	if n == 0 {
		return &LPSolution{Success: false}
	}

	// === 步骤1：变量替换 x = LB + x'，确保 x' >= 0 ===
	// 等式约束: Aeq * (LB + x') = Beq  =>  Aeq * x' = Beq - Aeq * LB
	beqAdj := make([]float64, len(model.Beq))
	for i := range model.Beq {
		beqAdj[i] = model.Beq[i]
		for j := 0; j < n; j++ {
			beqAdj[i] -= model.Aeq[i][j] * model.LB[j]
		}
	}

	// 不等式约束: Aub * (LB + x') <= Bub  =>  Aub * x' <= Bub - Aub * LB
	bubAdj := make([]float64, len(model.Bub))
	for i := range model.Bub {
		bubAdj[i] = model.Bub[i]
		for j := 0; j < n; j++ {
			bubAdj[i] -= model.Aub[i][j] * model.LB[j]
		}
	}

	// 收集所有约束（x' 空间的约束）
	var constraints []standardizedConstraint

	// 等式约束
	for i := range beqAdj {
		constraints = append(constraints, standardizedConstraint{
			coeffs: append([]float64(nil), model.Aeq[i]...),
			rhs:    beqAdj[i],
			typ:    eqConstraint,
		})
	}

	// <= 约束
	for i := range bubAdj {
		constraints = append(constraints, standardizedConstraint{
			coeffs: append([]float64(nil), model.Aub[i]...),
			rhs:    bubAdj[i],
			typ:    leConstraint,
		})
	}

	// 上界约束: x'_j <= UB[j] - LB[j]
	for j := 0; j < n; j++ {
		ubRange := model.UB[j] - model.LB[j]
		if !math.IsInf(ubRange, 1) && ubRange >= 0 {
			row := make([]float64, n)
			row[j] = 1.0
			constraints = append(constraints, standardizedConstraint{
				coeffs: row,
				rhs:    ubRange,
				typ:    leConstraint,
			})
		}
	}

	// === 步骤2：标准化约束（确保 RHS >= 0）===
	standardized := standardizeConstraints(constraints)

	// === 步骤3：构建单纯形表 ===
	numLE, numGE, numEQ := countConstraintTypes(standardized)
	numSlack := numLE
	numSurplus := numGE
	numArtificial := numGE + numEQ
	numCols := n + numSlack + numSurplus + numArtificial
	numRows := len(standardized)

	if numRows == 0 {
		return solveBoundedUnconstrained(model)
	}

	tableau := make([][]float64, numRows+1)
	for i := range tableau {
		tableau[i] = make([]float64, numCols+1)
	}

	artificialVars := make(map[int]bool)
	basis := make([]int, numRows)

	leCount := 0
	geCount := 0
	eqCount := 0

	for i, cons := range standardized {
		for j, a := range cons.coeffs {
			tableau[i][j] = a
		}

		switch cons.typ {
		case leConstraint:
			slackIdx := n + leCount
			tableau[i][slackIdx] = 1.0
			basis[i] = slackIdx
			leCount++
		case geConstraint:
			surplusIdx := n + numSlack + geCount
			tableau[i][surplusIdx] = -1.0
			artIdx := n + numSlack + numSurplus + eqCount + geCount
			tableau[i][artIdx] = 1.0
			artificialVars[artIdx] = true
			basis[i] = artIdx
			geCount++
		case eqConstraint:
			artIdx := n + numSlack + numSurplus + eqCount + geCount
			tableau[i][artIdx] = 1.0
			artificialVars[artIdx] = true
			basis[i] = artIdx
			eqCount++
		}

		tableau[i][numCols] = cons.rhs
	}

	// === 第一阶段：最小化人工变量之和 ===
	for i := 0; i < numRows; i++ {
		if artificialVars[basis[i]] {
			for j := 0; j <= numCols; j++ {
				tableau[numRows][j] += tableau[i][j]
			}
		}
	}
	for j := range tableau[numRows] {
		tableau[numRows][j] = -tableau[numRows][j]
	}

	if !simplexIterate(tableau, basis, numRows, numCols, artificialVars) {
		fmt.Println("Phase 1: iteration limit exceeded")
		return &LPSolution{Success: false}
	}

	phase1Obj := tableau[numRows][numCols]
	maxRHS := 1.0
	for i := 0; i < numRows; i++ {
		if tableau[i][numCols] > maxRHS {
			maxRHS = tableau[i][numCols]
		}
	}
	if math.Abs(phase1Obj) > 1e-6*math.Max(1.0, maxRHS) {
		fmt.Printf("Phase 1 failed: obj=%.6f (threshold=%.6f)\n", phase1Obj, 1e-6*math.Max(1.0, maxRHS))
		return &LPSolution{Success: false}
	}

	// === 第二阶段：移除人工变量，求解原问题 ===
	phase2NumCols := n + numSlack + numSurplus
	phase2Tableau := make([][]float64, numRows+1)
	for i := range phase2Tableau {
		phase2Tableau[i] = make([]float64, phase2NumCols+1)
	}
	for i := 0; i < numRows; i++ {
		for j := 0; j < phase2NumCols; j++ {
			phase2Tableau[i][j] = tableau[i][j]
		}
		phase2Tableau[i][phase2NumCols] = tableau[i][numCols]
	}

	for j := 0; j < n; j++ {
		phase2Tableau[numRows][j] = -model.C[j]
	}
	for j := n; j <= phase2NumCols; j++ {
		phase2Tableau[numRows][j] = 0
	}

	for i := 0; i < numRows; i++ {
		bj := basis[i]
		if bj < n && model.C[bj] != 0 {
			coef := model.C[bj]
			for j := 0; j <= phase2NumCols; j++ {
				phase2Tableau[numRows][j] -= coef * phase2Tableau[i][j]
			}
		}
	}

	if !simplexIterate(phase2Tableau, basis, numRows, phase2NumCols, nil) {
		fmt.Println("Phase 2: iteration limit exceeded")
		return &LPSolution{Success: false}
	}

	// === 提取解并还原变量替换 ===
	xPrime := make([]float64, n)
	for i := 0; i < numRows; i++ {
		if basis[i] < n {
			xPrime[basis[i]] = phase2Tableau[i][phase2NumCols]
		}
	}

	solution := make([]float64, n)
	objective := 0.0
	for j := 0; j < n; j++ {
		solution[j] = model.LB[j] + xPrime[j]
		objective += model.C[j] * solution[j]
	}

	// 验证边界
	boundsOK := true
	for j := 0; j < n; j++ {
		if solution[j] < model.LB[j]-1e-3 || solution[j] > model.UB[j]+1e-3 {
			fmt.Printf("Variable %d out of bounds: %.4f not in [%.4f, %.4f]\n", j, solution[j], model.LB[j], model.UB[j])
			boundsOK = false
		}
	}
	if !boundsOK {
		return &LPSolution{Success: false}
	}

	return &LPSolution{
		X:         solution,
		Objective: objective,
		Success:   true,
	}
}

// standardizeConstraints 标准化约束（确保RHS非负，同时翻转约束类型）
func standardizeConstraints(constraints []standardizedConstraint) []standardizedConstraint {
	var result []standardizedConstraint
	
	for _, cons := range constraints {
		if cons.rhs >= -1e-10 {
			result = append(result, cons)
		} else {
			// RHS为负，乘以-1
			newCoeffs := make([]float64, len(cons.coeffs))
			for j := range cons.coeffs {
				newCoeffs[j] = -cons.coeffs[j]
			}
			newRhs := -cons.rhs
			
			// 翻转约束类型
			newTyp := cons.typ
			switch cons.typ {
			case leConstraint:
				newTyp = geConstraint
			case geConstraint:
				newTyp = leConstraint
			case eqConstraint:
				newTyp = eqConstraint
			}
			
			result = append(result, standardizedConstraint{
				coeffs: newCoeffs,
				rhs:    newRhs,
				typ:    newTyp,
			})
		}
	}
	
	return result
}

// countConstraintTypes 统计各类约束数量
func countConstraintTypes(constraints []standardizedConstraint) (le, ge, eq int) {
	for _, cons := range constraints {
		switch cons.typ {
		case leConstraint:
			le++
		case geConstraint:
			ge++
		case eqConstraint:
			eq++
		}
	}
	return
}

// simplexIterate 单纯形迭代
func simplexIterate(tableau [][]float64, basis []int, numRows, numCols int, artificialVars map[int]bool) bool {
	const eps = 1e-9
	maxIter := numRows * numCols * 100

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
				if ratio < minRatio-eps {
					minRatio = ratio
					leaving = i
				} else if math.Abs(ratio-minRatio) < eps && leaving >= 0 && basis[i] > basis[leaving] {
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

// solveBoundedUnconstrained 求解无行约束问题（仅变量边界）
func solveBoundedUnconstrained(model *LPModel) *LPSolution {
	n := len(model.C)
	solution := make([]float64, n)
	objective := 0.0
	for j := 0; j < n; j++ {
		c := model.C[j]
		lb := model.LB[j]
		ub := model.UB[j]
		if c > 0 {
			// 最小化问题，正系数取下界
			solution[j] = lb
		} else {
			// 负系数或零系数取上界
			solution[j] = ub
		}
		objective += c * solution[j]
	}
	return &LPSolution{X: solution, Objective: objective, Success: true}
}
