package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

const magic = "HITSUJI\x00"
const formatVersion = 1

var palette = map[byte][3]byte{
	'W': {244, 242, 232},
	'w': {196, 198, 194},
	'K': {52, 48, 56},
	'E': {250, 250, 246},
	'P': {238, 150, 160},
	'R': {214, 64, 74},
	'G': {248, 196, 64},
}

type Meta struct {
	To   string `json:"to"`
	From string `json:"from"`
}

type ChunkInfo struct {
	Tag  string
	Size int
}

type Nenga struct {
	Meta   Meta
	Msg    string
	Art    []byte
	W, H   int
	Chunks []ChunkInfo
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "nenga: "+msg)
	os.Exit(1)
}

func decode(b []byte) (*Nenga, error) {
	if len(b) < 12 || string(b[:8]) != magic {
		return nil, errors.New("not a .nenga file (bad magic)")
	}
	ver := binary.LittleEndian.Uint16(b[8:10])
	if ver != formatVersion {
		return nil, fmt.Errorf("unsupported format version %d", ver)
	}
	count := int(binary.LittleEndian.Uint16(b[10:12]))
	n := &Nenga{}
	off := 12
	for i := 0; i < count; i++ {
		if off+8 > len(b) {
			return nil, errors.New("truncated chunk header")
		}
		tag := string(b[off : off+4])
		size := int(binary.LittleEndian.Uint32(b[off+4 : off+8]))
		off += 8
		if off+size > len(b) {
			return nil, errors.New("truncated chunk data")
		}
		data := b[off : off+size]
		off += size
		n.Chunks = append(n.Chunks, ChunkInfo{Tag: tag, Size: size})
		switch tag {
		case "META":
			if err := json.Unmarshal(data, &n.Meta); err != nil {
				return nil, err
			}
		case "MSG ":
			n.Msg = string(data)
		case "ART ":
			if len(data) < 4 {
				return nil, errors.New("short ART chunk")
			}
			n.W = int(binary.LittleEndian.Uint16(data[0:2]))
			n.H = int(binary.LittleEndian.Uint16(data[2:4]))
			n.Art = data[4:]
			if n.W <= 0 || n.H <= 0 || len(n.Art) != n.W*n.H {
				return nil, errors.New("bad ART dimensions")
			}
		}
	}
	return n, nil
}

func chunk(tag string, data []byte) []byte {
	out := make([]byte, 8+len(data))
	copy(out[:4], tag)
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(data)))
	copy(out[8:], data)
	return out
}

func encode(n *Nenga) ([]byte, error) {
	mb, err := json.Marshal(n.Meta)
	if err != nil {
		return nil, err
	}
	var chunks [][]byte
	chunks = append(chunks, chunk("META", mb))
	if n.Msg != "" {
		chunks = append(chunks, chunk("MSG ", []byte(n.Msg)))
	}
	if n.W > 0 && n.H > 0 {
		art := make([]byte, 4+len(n.Art))
		binary.LittleEndian.PutUint16(art[0:2], uint16(n.W))
		binary.LittleEndian.PutUint16(art[2:4], uint16(n.H))
		copy(art[4:], n.Art)
		chunks = append(chunks, chunk("ART ", art))
	}
	out := append([]byte(magic), 0, 0, 0, 0)
	binary.LittleEndian.PutUint16(out[8:10], formatVersion)
	binary.LittleEndian.PutUint16(out[10:12], uint16(len(chunks)))
	for _, c := range chunks {
		out = append(out, c...)
	}
	return out, nil
}

func colorize(p byte, fg bool) string {
	c, ok := palette[p]
	if !ok {
		if fg {
			return "\x1b[39m"
		}
		return "\x1b[49m"
	}
	if fg {
		return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c[0], c[1], c[2])
	}
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c[0], c[1], c[2])
}

func pixel(n *Nenga, x, y int) byte {
	if x < 0 || y < 0 || x >= n.W || y >= n.H {
		return '.'
	}
	return n.Art[y*n.W+x]
}

func drawArt(n *Nenga) {
	for y := 0; y < n.H; y += 2 {
		var sb strings.Builder
		for x := 0; x < n.W; x++ {
			t := pixel(n, x, y)
			b := pixel(n, x, y+1)
			_, okT := palette[t]
			_, okB := palette[b]
			switch {
			case !okT && !okB:
				sb.WriteString("\x1b[0m  ")
			case okT && okB:
				sb.WriteString(colorize(t, true) + colorize(b, false) + "▀")
			case okT:
				sb.WriteString(colorize(t, true) + "\x1b[49m▀")
			default:
				sb.WriteString(colorize(b, true) + "\x1b[49m▄")
			}
		}
		sb.WriteString("\x1b[0m")
		fmt.Println(sb.String())
	}
}

func render(n *Nenga, toOverride string, raw bool) {
	to := n.Meta.To
	if toOverride != "" {
		to = toOverride
	}
	head := "  NENGA 2027"
	if to != "" {
		head += "   to " + to
	}
	if n.Meta.From != "" {
		head += "   from " + n.Meta.From
	}
	fmt.Println(head)
	fmt.Println()
	if n.W > 0 && n.H > 0 {
		drawArt(n)
		fmt.Println()
	}
	if n.Msg != "" {
		if raw {
			fmt.Println("  " + n.Msg)
		} else {
			fmt.Print("  ")
			for _, r := range n.Msg {
				fmt.Printf("%c", r)
				time.Sleep(40 * time.Millisecond)
			}
			fmt.Println()
		}
	}
}

func parseArgs(args []string) ([]string, map[string]string) {
	flags := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			k := strings.TrimPrefix(a, "--")
			if strings.Contains(k, "=") {
				parts := strings.SplitN(k, "=", 2)
				flags[parts[0]] = parts[1]
			} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				flags[k] = args[i+1]
				i++
			} else {
				flags[k] = "true"
			}
		} else {
			pos = append(pos, a)
		}
	}
	return pos, flags
}

func cmdOpen(args []string) {
	pos, flags := parseArgs(args)
	if len(pos) < 1 {
		fatal("usage: nenga open <file.nenga> [--to NAME] [--raw]")
	}
	data, err := os.ReadFile(pos[0])
	if err != nil {
		fatal(err.Error())
	}
	n, err := decode(data)
	if err != nil {
		fatal(err.Error())
	}
	render(n, flags["to"], flags["raw"] != "")
}

func cmdInfo(args []string) {
	pos, _ := parseArgs(args)
	if len(pos) < 1 {
		fatal("usage: nenga info <file.nenga>")
	}
	data, err := os.ReadFile(pos[0])
	if err != nil {
		fatal(err.Error())
	}
	n, err := decode(data)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Printf("format : NENGA v%d\n", formatVersion)
	fmt.Printf("bytes  : %d\n", len(data))
	fmt.Printf("to     : %s\n", n.Meta.To)
	fmt.Printf("from   : %s\n", n.Meta.From)
	fmt.Printf("art    : %dx%d\n", n.W, n.H)
	fmt.Printf("msg    : %s\n", n.Msg)
	fmt.Println("chunks :")
	for _, c := range n.Chunks {
		fmt.Printf("  %-4s %6d bytes\n", c.Tag, c.Size)
	}
}

func cmdPack(args []string) {
	pos, flags := parseArgs(args)
	if len(pos) < 2 {
		fatal("usage: nenga pack <art.txt> <out.nenga> [--to X] [--from Y] [--msg TEXT]")
	}
	raw, err := os.ReadFile(pos[0])
	if err != nil {
		fatal(err.Error())
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		fatal("art file is empty")
	}
	w := 0
	for _, ln := range lines {
		if r := []rune(ln); len(r) > w {
			w = len(r)
		}
	}
	h := len(lines)
	if h%2 == 1 {
		h++
	}
	art := make([]byte, w*h)
	for y := 0; y < h; y++ {
		var rs []rune
		if y < len(lines) {
			rs = []rune(lines[y])
		}
		for x := 0; x < w; x++ {
			ch := byte('.')
			if x < len(rs) {
				r, ok := runeToByte(rs[x])
				if !ok {
					fatal(fmt.Sprintf("art line %d col %d: unknown char %q", y+1, x+1, string(rs[x])))
				}
				ch = r
			}
			if _, ok := palette[ch]; !ok {
				ch = '.'
			}
			art[y*w+x] = ch
		}
	}
	msg := flags["msg"]
	if msg == "" {
		msg = "本年もよろしくお願いします"
	}
	n := &Nenga{Meta: Meta{To: flags["to"], From: flags["from"]}, Msg: msg, Art: art, W: w, H: h}
	out, err := encode(n)
	if err != nil {
		fatal(err.Error())
	}
	if err := os.WriteFile(pos[1], out, 0o644); err != nil {
		fatal(err.Error())
	}
	fmt.Printf("wrote %s (%d bytes, %dx%d)\n", pos[1], len(out), w, h)
}

func runeToByte(r rune) (byte, bool) {
	if r == ' ' || r == '.' {
		return '.', true
	}
	if r > 127 {
		return 0, false
	}
	return byte(r), true
}

const sheepArt = `
................................................
................................................
....................WWWWWWWWWWWWWWW.............
...................WWWWWWWWWWWWWWWWW............
..............WWWWWWWWWWWWWWWWWWWWWWWWWWW.......
...........WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW......
..........WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW......
.....KKKKKKKWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW.....
KKKKKKKKKKKKKKKKKWWWWWWWWWWWWWWWWWWWWWWWWWWW....
KKPPKKKKKKKKKKPPKKWWWWWWWWWWWWWWWWWWWWWWWWWWW...
KKKKKEEKKKEEKKKKKWWWWWWWWWWWWWWWWWWWWWWWWWWWW...
..KKKEEKKKEEKKKWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW..
....KKKKKKKKKWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW...
...KKKKKKKKKKWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW....
..KKKKKPPPKKKwwwwwwwwwwwwwwwwwwwwwwwwwwwwww.....
...KKKKPPPKKwwwwwwwwwwwwwwwwwwwwwwwwwwwwww......
....KKKK......w.KKwwwwwwwwwwwwwwwwwwwwwwKK......
......K.........KKKwwwwwwwKwwwwwwwK..w.KKK......
................KKK...w.KKK...w.KKK....KKK......
................KKK.....KKK.....KKK....KKK......
................KKK.....KKK.....KKK....KKK......
................................................
................................................
................................................
................................................
................................................
`

func cmdDemo(args []string) {
	pos, flags := parseArgs(args)
	outPath := "2027.nenga"
	if len(pos) > 0 {
		outPath = pos[0]
	}
	to := flags["to"]
	if to == "" {
		to = "太郎"
	}
	from := flags["from"]
	if from == "" {
		from = "花子"
	}
	tmp := strings.Split(strings.TrimPrefix(sheepArt, "\n"), "\n")
	if len(tmp) > 0 && tmp[len(tmp)-1] == "" {
		tmp = tmp[:len(tmp)-1]
	}
	w := 0
	for _, ln := range tmp {
		if r := []rune(ln); len(r) > w {
			w = len(r)
		}
	}
	h := len(tmp)
	if h%2 == 1 {
		h++
	}
	art := make([]byte, w*h)
	for y := 0; y < h; y++ {
		var rs []rune
		if y < len(tmp) {
			rs = []rune(tmp[y])
		}
		for x := 0; x < w; x++ {
			ch := byte('.')
			if x < len(rs) {
				ch = byte(rs[x])
			}
			art[y*w+x] = ch
		}
	}
	n := &Nenga{
		Meta: Meta{To: to, From: from},
		Msg:  "本年もよろしくお願いします。よい未年に！",
		Art:  art,
		W:    w,
		H:    h,
	}
	out, err := encode(n)
	if err != nil {
		fatal(err.Error())
	}
	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		fatal(err.Error())
	}
	fmt.Printf("wrote %s (%d bytes, %dx%d)\n", outPath, len(out), w, h)
}

func usage() {
	fmt.Print(`nenga - engine and toolchain for the .nenga greeting format (v1)

usage:
  nenga open <file.nenga> [--to NAME] [--raw]
  nenga info <file.nenga>
  nenga pack <art.txt> <out.nenga> [--to X] [--from Y] [--msg TEXT]
  nenga demo [out.nenga]

format:
  magic  "HITSUJI\\0" + version(u16 LE) + chunk count(u16 LE)
  chunk  tag(4 bytes) + length(u32 LE) + payload
  tags   META (JSON {to,from}), MSG  (UTF-8), ART  (w u16, h u16, palette chars)
  art    '.' transparent / W wool / w shadow / K face / E eye / P pink / R red / G gold
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "open":
		cmdOpen(os.Args[2:])
	case "info":
		cmdInfo(os.Args[2:])
	case "pack":
		cmdPack(os.Args[2:])
	case "demo":
		cmdDemo(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fatal("unknown command " + os.Args[1])
	}
}
