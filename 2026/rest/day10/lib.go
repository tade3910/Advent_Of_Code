package day10

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"rest/util"
	"strconv"
	"strings"
)

const (
	PATH    rune = '.'
	CRYSTAL rune = '#'
	ROBOT   rune = '@'
	SHELTER rune = 'S'
)

type region struct {
	world  [][]rune
	robots map[util.Position]bool
	rows   int
	cols   int
}

func (r *region) isValid(pos util.Position) bool {
	if pos.Col >= 0 && pos.Col < r.cols && pos.Row >= 0 && pos.Row < r.rows {
		cur := r.world[pos.Row][pos.Col]
		return cur != CRYSTAL
	}
	return false
}

type move struct {
	util.Direction
	util.Position
	Moves int
}

func (r *region) moveRobot(cur move, queu []move, visited map[util.Position]bool) []move {
	rPos := cur.Position
	moves := cur.Moves + 1
	up := move{
		Direction: util.UP,
		Row:       rPos.Row - 1, Col: rPos.Col,
		Moves: moves,
	}
	down := move{
		Direction: util.DOWN,
		Row:       rPos.Row + 1, Col: rPos.Col,
		Moves: moves,
	}
	left := move{
		Direction: util.LEFT,
		Row:       rPos.Row, Col: rPos.Col - 1,
		Moves: moves,
	}
	right := move{
		Direction: util.RIGHT,
		Row:       rPos.Row, Col: rPos.Col + 1,
		Moves: moves,
	}

	for _, pos := range []move{up, down, left, right} {
		if r.isValid(pos.Position) && !visited[pos.Position] {
			queu = append(queu, pos)
			visited[pos.Position] = true
		}
	}
	return queu
}

func (r *region) moveRobotToShelter(rPos util.Position) int {
	queu := []move{{
		Position: rPos,
		Moves:    0,
	}}
	visited := map[util.Position]bool{
		rPos: true,
	}

	for head := 0; head < len(queu); head++ {
		cur := queu[head]

		if r.world[cur.Row][cur.Col] == SHELTER {
			return cur.Moves
		}

		queu = r.moveRobot(cur, queu, visited)
	}

	log.Fatalf("should be impossible to get here")
	return -1
}

func (r *region) moveRobotsToShelter() int {
	moves := 0
	for rPos := range r.robots {
		curr := r.moveRobotToShelter(rPos)
		moves += curr
	}
	return moves
}

type state struct {
	robots []util.Position
	moves  int
}

func (r *region) tryMove(pos util.Position, d util.Direction) util.Position {
	newPos := pos.Move(d)
	if !newPos.IsValid(r.cols, r.rows) || r.world[newPos.Row][newPos.Col] == CRYSTAL {
		// out of bounds so can't do none
		return pos
	}
	return newPos
}

func (r *region) broadcastMove(s *state, d util.Direction) *state {
	robots := make([]util.Position, len(s.robots))
	for i, robot := range s.robots {
		newPos := r.tryMove(robot, d)
		for j := range i {
			if robots[j] == newPos {
				return nil // overlap
			}
		}
		robots[i] = newPos
	}
	return &state{
		robots: robots,
		moves:  s.moves + 1,
	}
}

func (s *state) hash() string {
	var buf []byte
	for _, robot := range s.robots {
		buf = append(buf, '(')
		buf = strconv.AppendInt(buf, int64(robot.Row), 10)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, int64(robot.Col), 10)
		buf = append(buf, ')')
	}
	return string(buf)
}

func (r *region) nextBroadcast(cur *state, queu []state, visited map[string]bool) []state {
	for _, direction := range []util.Direction{util.UP, util.DOWN, util.LEFT, util.RIGHT} {
		n := r.broadcastMove(cur, direction)
		if n == nil {
			continue
		}

		// Skip no-op moves where no robot changed position.
		unchanged := true
		for i := range cur.robots {
			if n.robots[i] != cur.robots[i] {
				unchanged = false
				break
			}
		}
		if unchanged {
			continue
		}

		h := n.hash()
		if visited[h] {
			continue
		}
		visited[h] = true
		queu = append(queu, *n)
	}
	return queu
}

func (s *state) allInShelter(shelters map[util.Position]bool) bool {
	for _, p := range s.robots {
		if !shelters[p] {
			return false
		}
	}
	return true
}

func (r *region) solveBroadCast() int {
	robots := []util.Position{}
	for robot := range r.robots {
		robots = append(robots, robot)
	}
	shelters := make(map[util.Position]bool)
	for r, row := range r.world {
		for c, col := range row {
			if col == SHELTER {
				shelters[util.Position{
					Col: c,
					Row: r,
				}] = true
			}
		}
	}

	queu := []state{{robots: robots, moves: 0}}
	visited := map[string]bool{
		queu[0].hash(): true,
	}

	for head := 0; head < len(queu); head++ {
		cur := queu[head]
		if cur.allInShelter(shelters) {
			return cur.moves
		}
		queu = r.nextBroadcast(&cur, queu, visited)
	}

	log.Fatalf("should be impossible to get here")
	return -1
}

type pqItem struct {
	state    state
	priority int // f = moves + h
	index    int
}

type priorityQueue []*pqItem

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].priority < pq[j].priority }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x any) {
	item := x.(*pqItem)
	item.index = len(*pq)
	*pq = append(*pq, item)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[:n-1]
	return item
}

func (r *region) computeShelterDist() [][]int {
	const inf = 1 << 30
	dist := make([][]int, r.rows)
	queue := []util.Position{}

	for row := 0; row < r.rows; row++ {
		dist[row] = make([]int, r.cols)
		for col := 0; col < r.cols; col++ {
			if r.world[row][col] == SHELTER {
				dist[row][col] = 0
				queue = append(queue, util.Position{Row: row, Col: col})
			} else {
				dist[row][col] = inf
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, dir := range []util.Direction{util.UP, util.DOWN, util.LEFT, util.RIGHT} {
			next := cur.Move(dir)
			if !next.IsValid(r.cols, r.rows) || r.world[next.Row][next.Col] == CRYSTAL {
				continue
			}
			if dist[next.Row][next.Col] > dist[cur.Row][cur.Col]+1 {
				dist[next.Row][next.Col] = dist[cur.Row][cur.Col] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func heuristic(positions []util.Position, shelterDist [][]int) int {
	maxDist := 0
	for _, p := range positions {
		d := shelterDist[p.Row][p.Col]
		if d > maxDist {
			maxDist = d
		}
	}
	return maxDist
}

func (r *region) solveBroadCastAStar() int {
	shelterDist := r.computeShelterDist()

	robots := make([]util.Position, 0, len(r.robots))
	for robot := range r.robots {
		robots = append(robots, robot)
	}

	shelters := make(map[util.Position]bool)
	for rowIdx, row := range r.world {
		for colIdx, cell := range row {
			if cell == SHELTER {
				shelters[util.Position{Col: colIdx, Row: rowIdx}] = true
			}
		}
	}

	start := state{robots: robots, moves: 0}
	startH := heuristic(start.robots, shelterDist)

	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &pqItem{state: start, priority: startH})

	// Track best moves seen for each state key so re-visiting via a shorter path is allowed.
	bestMoves := map[string]int{
		start.hash(): 0,
	}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*pqItem).state
		if cur.moves > bestMoves[cur.hash()] {
			continue
		}
		if cur.allInShelter(shelters) {
			return cur.moves
		}

		for _, dir := range []util.Direction{util.UP, util.DOWN, util.LEFT, util.RIGHT} {
			nextPtr := r.broadcastMove(&cur, dir)
			if nextPtr == nil {
				continue
			}
			next := *nextPtr
			h := next.hash()
			if prev, seen := bestMoves[h]; seen && next.moves >= prev {
				continue
			}
			bestMoves[h] = next.moves
			heap.Push(pq, &pqItem{
				state:    next,
				priority: next.moves + heuristic(next.robots, shelterDist),
			})
		}
	}

	log.Fatalf("should be impossible to get here")
	return -1
}

type labyrinth struct {
	regions []region
}

func newRegion(world [][]rune, robots map[util.Position]bool) region {
	return region{
		robots: robots,
		world:  world,
		rows:   len(world),
		cols:   len(world[0]),
	}
}

func NewLabyrinth(fileName string) labyrinth {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	regions := []region{}
	robots := make(map[util.Position]bool)
	world := [][]rune{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			// end of region
			regions = append(regions, newRegion(world, robots))
			robots = make(map[util.Position]bool)
			world = [][]rune{}
			continue
		}

		curRow := []rune(line)
		row := len(world)
		world = append(world, curRow)
		for col, char := range line {
			if char == ROBOT {
				robots[util.Position{Col: col, Row: row}] = true
			}
		}
	}
	regions = append(regions, newRegion(world, robots))

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return labyrinth{
		regions: regions,
	}
}

func (l *labyrinth) MoveRobots(part2 bool) int {
	moves := 1
	for _, r := range l.regions {
		cur := 1
		if part2 {
			//bfs was too slow :/
			// cur = r.solveBroadCast()
			cur = r.solveBroadCastAStar()
		} else {
			cur = r.moveRobotsToShelter()
		}
		fmt.Println(cur)
		moves *= cur
	}
	return moves
}
