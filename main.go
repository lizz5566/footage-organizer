// 素材归档助手 Footage Organizer
//
// 把散落在各处的视频、音频、图片素材，按日期和项目自动归档、重命名。
// Organize scattered video / audio / image footage into folders by date
// and project, with consistent file names.
//
// 双击运行进入交互模式；也可以带参数在命令行运行。
// Double-click for interactive mode, or run with flags in a terminal.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var mediaExts = map[string]bool{
	// video
	".mp4": true, ".mov": true, ".mkv": true, ".avi": true, ".mxf": true,
	".mts": true, ".m2ts": true, ".wmv": true, ".flv": true, ".webm": true,
	// audio
	".wav": true, ".mp3": true, ".m4a": true, ".aac": true, ".flac": true, ".ogg": true,
	// image
	".jpg": true, ".jpeg": true, ".png": true, ".heic": true, ".heif": true,
	".dng": true, ".cr2": true, ".cr3": true, ".nef": true, ".arw": true,
	".tif": true, ".tiff": true,
}

var dateRe = regexp.MustCompile(`(20\d{2})[-_]?([01]\d)[-_]?([0-3]\d)`)
var badChars = regexp.MustCompile(`[\\/:*?"<>|]`)

func sanitize(name string) string {
	return strings.TrimSpace(badChars.ReplaceAllString(name, "_"))
}

// fileDate 优先从文件名解析日期，解析不到用文件修改时间。
func fileDate(path string, info os.FileInfo) time.Time {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if m := dateRe.FindStringSubmatch(base); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.Local)
		}
	}
	return info.ModTime()
}

type move struct{ src, dst string }

func collect(source string, recursive bool) ([]string, error) {
	var files []string
	walk := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if path != source && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}
		if mediaExts[strings.ToLower(filepath.Ext(path))] {
			files = append(files, path)
		}
		return nil
	}
	err := filepath.Walk(source, walk)
	sort.Strings(files)
	return files, err
}

func plan(source, dest, project, by, template string, recursive bool) ([]move, error) {
	files, err := collect(source, recursive)
	if err != nil {
		return nil, err
	}
	seq := map[string]int{}
	used := map[string]bool{}
	var moves []move

	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		dt := fileDate(f, info)
		dateStr := dt.Format("2006-01-02")
		timeStr := dt.Format("150405")

		var folder string
		switch by {
		case "date":
			folder = filepath.Join(dest, dateStr)
		case "project":
			folder = filepath.Join(dest, sanitize(project))
		default: // date-project
			folder = filepath.Join(dest, sanitize(project), dateStr)
		}

		seq[folder]++
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f), "."))
		orig := sanitize(strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
		name := strings.NewReplacer(
			"{date}", dateStr,
			"{time}", timeStr,
			"{project}", sanitize(project),
			"{seq}", fmt.Sprintf("%03d", seq[folder]),
			"{orig}", orig,
			"{ext}", ext,
		).Replace(template)

		target := filepath.Join(folder, name)
		candidate := target
		for n := 1; used[candidate] || exists(candidate); n++ {
			candidate = filepath.Join(folder,
				fmt.Sprintf("%s_%d%s", strings.TrimSuffix(name, filepath.Ext(name)), n, filepath.Ext(name)))
		}
		used[candidate] = true
		moves = append(moves, move{f, candidate})
	}
	return moves, nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	if info, err := os.Stat(src); err == nil {
		os.Chtimes(dst, info.ModTime(), info.ModTime())
	}
	return nil
}

func run(source, dest, project, by, mode, template string, recursive, apply bool) {
	if dest == "" {
		dest = filepath.Join(source, "_归档")
	}
	moves, err := plan(source, dest, project, by, template, recursive)
	if err != nil {
		fmt.Println("出错了：", err)
		return
	}
	if len(moves) == 0 {
		fmt.Println("没有找到可归档的素材文件（视频/音频/图片）。")
		return
	}
	action := "复制"
	if mode == "move" {
		action = "移动"
	}
	fmt.Printf("共找到 %d 个素材文件，计划%s到：%s\n\n", len(moves), action, dest)
	for _, m := range moves {
		rel, _ := filepath.Rel(dest, m.dst)
		fmt.Printf("  %s  ->  %s\n", filepath.Base(m.src), rel)
	}
	if !apply {
		fmt.Println("\n这是预览模式，没有动任何文件。")
		return
	}
	done := 0
	for _, m := range moves {
		if err := os.MkdirAll(filepath.Dir(m.dst), 0o755); err != nil {
			fmt.Println("建文件夹失败：", err)
			continue
		}
		var err error
		if mode == "move" {
			err = os.Rename(m.src, m.dst)
			if err != nil { // 跨盘移动
				if err = copyFile(m.src, m.dst); err == nil {
					os.Remove(m.src)
				}
			}
		} else {
			err = copyFile(m.src, m.dst)
		}
		if err != nil {
			fmt.Printf("处理 %s 失败：%v\n", filepath.Base(m.src), err)
			continue
		}
		done++
	}
	fmt.Printf("\n完成：已%s %d 个文件到 %s\n", action, done, dest)
}

// interactive 双击运行时的交互模式。
func interactive() {
	reader := bufio.NewReader(os.Stdin)
	ask := func(prompt string) string {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		return strings.Trim(strings.TrimSpace(line), "\"")
	}

	fmt.Println("素材归档助手 Footage Organizer")
	fmt.Println("把素材按 项目/日期 自动归档重命名。先预览，确认了才执行。")
	fmt.Println()

	source := ask("素材文件夹路径（可以直接把文件夹拖进来再回车）：")
	if source == "" {
		fmt.Println("没输入路径，退出。")
		pause(reader)
		return
	}
	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		fmt.Println("这个文件夹不存在，请检查路径。")
		pause(reader)
		return
	}
	project := ask("项目名（比如：万能资讯）：")
	if project == "" {
		project = "未命名项目"
	}
	modeAns := ask("复制还是移动？直接回车=复制（安全），输入 m=移动：")
	mode := "copy"
	if strings.EqualFold(modeAns, "m") {
		mode = "move"
	}

	fmt.Println()
	run(source, "", project, "date-project", mode, "{date}_{project}_{seq}.{ext}", false, false)

	ans := ask("\n确认执行吗？输入 y 执行，直接回车取消：")
	if strings.EqualFold(ans, "y") {
		fmt.Println()
		run(source, "", project, "date-project", mode, "{date}_{project}_{seq}.{ext}", false, true)
	} else {
		fmt.Println("已取消，没有动任何文件。")
	}
	pause(reader)
}

func pause(reader *bufio.Reader) {
	fmt.Print("\n按回车退出...")
	reader.ReadString('\n')
}

func main() {
	if len(os.Args) == 1 {
		interactive()
		return
	}
	dest := flag.String("dest", "", "目标文件夹（默认：源文件夹下的 _归档）")
	project := flag.String("project", "未命名项目", "项目名")
	by := flag.String("by", "date-project", "归档方式：date / project / date-project")
	mode := flag.String("mode", "copy", "copy=复制（默认）/ move=移动")
	template := flag.String("template", "{date}_{project}_{seq}.{ext}",
		"重命名模板，可用 {date} {time} {project} {seq} {orig} {ext}")
	recursive := flag.Bool("recursive", false, "连子文件夹一起处理")
	apply := flag.Bool("apply", false, "真正执行；不加则只预览")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("用法：footage-organizer <源文件夹> [--project 项目名] [--apply]")
		fmt.Println("不带参数双击运行，进入交互模式。")
		os.Exit(1)
	}
	source := flag.Arg(0)
	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		fmt.Println("源文件夹不存在：", source)
		os.Exit(1)
	}
	run(source, *dest, *project, *by, *mode, *template, *recursive, *apply)
}
