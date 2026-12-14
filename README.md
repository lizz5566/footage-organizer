# 素材归档助手 Footage Organizer

把散落在各处的视频、音频、图片素材，按日期和项目自动归档、重命名。
一个剪辑师为自己写的小工具：拍完的素材倒进一个文件夹，运行一次，
就变成整整齐齐的「项目 / 日期 / 日期_项目_序号」结构。

Organize scattered video, audio, and image footage into clean
`Project / Date / Date_Project_Seq` folders with consistent names.
Built by a freelance video editor who got tired of renaming files by hand.

## 功能 Features

- 自动识别视频 / 音频 / 图片素材（mp4、mov、mxf、wav、jpg、raw 等）
- 日期优先从文件名解析（`20261214`、`2026-12-14`），解析不到用文件修改时间
- 三种归档方式：只按日期、只按项目、项目/日期
- 重命名模板可自定义：`{date}` `{time}` `{project}` `{seq}` `{orig}` `{ext}`
- **默认预览模式**，先看计划再执行；复制或移动可选；重名自动加后缀，绝不覆盖
- 零依赖，只用 Python 标准库

- Detects video / audio / image files (mp4, mov, mxf, wav, jpg, raw, ...)
- Date from filename first (`20261214`, `2026-12-14`), file mtime as fallback
- Organize by date, by project, or project/date
- Custom rename templates: `{date}` `{time}` `{project}` `{seq}` `{orig}` `{ext}`
- **Dry-run by default**; copy or move; never overwrites existing files
- Zero dependencies, Python standard library only

## 下载 Download

**Windows 用户**：到 [Releases](https://github.com/lizz5566/footage-organizer/releases)
下载 `footage-organizer.exe`，双击运行，把素材文件夹拖进窗口即可，不用装任何东西。
（Windows 若弹安全警告，点「更多信息 → 仍要运行」。）

**Windows**: grab `footage-organizer.exe` from
[Releases](https://github.com/lizz5566/footage-organizer/releases),
double-click, drag your footage folder in. Nothing to install.

## 用法 Usage

需要 Python 3.8+。Requires Python 3.8+.

```bash
# 预览：看看会怎么归档（不动文件）
# Preview only, nothing is changed
python organizer.py D:\素材 --project 万能资讯

# 确认无误后真正执行（默认复制，原文件保留）
# Apply for real (copies by default, originals stay)
python organizer.py D:\素材 --project 万能资讯 --apply

# 移动而不是复制，连子文件夹一起处理
# Move instead of copy, include subfolders
python organizer.py D:\素材 --project 婚礼跟拍 --mode move --recursive --apply

# 自定义命名：保留原名
# Custom naming, keep original name
python organizer.py D:\素材 --project 采访 --template "{date}_{orig}.{ext}" --apply
```

## 参数 Options

| 参数 | 说明 |
|---|---|
| `source` | 源文件夹 |
| `--dest` | 目标文件夹（默认：源文件夹下的 `_归档`） |
| `--project` | 项目名（默认：未命名项目） |
| `--by` | `date` / `project` / `date-project`（默认） |
| `--mode` | `copy`（默认）/ `move` |
| `--template` | 重命名模板（默认：`{date}_{project}_{seq}.{ext}`） |
| `--recursive` | 连子文件夹一起处理 |
| `--apply` | 真正执行；不加则只预览 |

## 路线图 Roadmap

- [ ] 读取视频元数据里的真实拍摄时间（EXIF / QuickTime）
- [ ] 图形界面，拖拽文件夹即可
- [x] 打包成 Windows exe，免装 Python（Go 版，见 Releases）
- [ ] 按相机型号 / 分辨率再分一层

## 许可 License

MIT
