package day12

import (
	"bufio"
	"log"
	"os"
	"rest/util"
	"strings"
)

type route struct {
	start util.Position
	end   util.Position
	steps int
}

type room struct {
	name     rune
	template [][]rune
	routes   []route
	rows     int
	cols     int
}

const (
	WALL  rune = '#'
	SPACE rune = '.'
)

type move struct {
	util.Position
	steps int
}

type mundaneMap struct {
	world [][]rune
	rows  int
	cols  int
}

func (m *mundaneMap) tryStep(pos *util.Position, d util.Direction) *util.Position {
	newPos := pos.Move(d)
	if !newPos.IsValid(m.cols, m.rows) || m.world[newPos.Row][newPos.Col] == WALL {
		// out of bounds so can't do none
		return nil
	}
	return &newPos
}

func (m *mundaneMap) nextMove(cur *move, visited map[util.Position]bool, queu []move) []move {
	for _, direction := range []util.Direction{util.UP, util.DOWN, util.LEFT, util.RIGHT} {
		n := m.tryStep(&cur.Position, direction)
		if n == nil || visited[*n] {
			continue
		}
		visited[*n] = true
		queu = append(queu, move{
			Position: *n,
			steps:    cur.steps + 1,
		})
	}
	return queu
}

func (m *mundaneMap) stepsToEnd(start util.Position, end util.Position) int {

	queu := []move{{
		Position: start,
		steps:    0,
	}}
	visited := map[util.Position]bool{
		queu[0].Position: true,
	}

	for head := 0; head < len(queu); head++ {
		current := queu[head]
		if current.Position == end {
			return current.steps
		}
		queu = m.nextMove(&current, visited, queu)
	}
	return -1
}

func (m *mundaneMap) getRoutes() []route {
	spaces := [4]util.Position{}
	idx := 0
	for r, row := range m.world {
		for c, col := range row {
			onBorder := r == 0 || r == m.rows-1 || c == 0 || c == m.cols-1
			if col == SPACE && onBorder {
				spaces[idx] = util.Position{
					Row: r,
					Col: c,
				}
				idx++
			}
		}
	}
	routes := []route{}
	for i, start := range spaces {
		for j, end := range spaces {
			if i == j {
				continue
			}
			steps := m.stepsToEnd(start, end)
			if steps == -1 {
				continue
			}
			routes = append(routes, route{
				start: start,
				end:   end,
				steps: steps,
			})
		}
	}
	return routes
}

type section int

const (
	title section = iota
	recursive
	mundane
)

func parseTitle(line string) rune {
	rest := strings.TrimPrefix(line, `Room "`)
	end := strings.IndexByte(rest, '"')
	return rune(rest[:end][0])
}

func newRoom(t rune, m, template [][]rune) room {
	rows := len(m)
	cols := len(m[0])
	mmap := mundaneMap{
		world: m,
		rows:  rows,
		cols:  cols,
	}
	return room{
		name:     t,
		template: template,
		routes:   mmap.getRoutes(),
		rows:     rows,
		cols:     cols,
	}
}

func GetRooms(fileName string) []room {
	rooms := []room{}
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	curSection := title
	wasSpace := false
	var t rune
	m := [][]rune{}
	template := [][]rune{}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			if !wasSpace {
				switch curSection {
				case title:
					curSection = recursive
				case recursive:
					curSection = mundane
				case mundane:
					rooms = append(rooms, newRoom(t, m, template))
					m = [][]rune{}
					template = [][]rune{}
					curSection = title
				}
				wasSpace = true
			}
			continue
		}

		wasSpace = false
		switch curSection {
		case title:
			t = parseTitle(line)
		case recursive:
			template = append(template, []rune(line))
		case mundane:
			m = append(m, []rune(line))
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	rooms = append(rooms, newRoom(t, m, template))

	return rooms
}
