# PROMPTS.md

Raw prompts used with Claude Code (Claude Opus 4.6) during development.

---
## Prompt 1 — Xây dựng CLAUDE.md
```
với yêu cầu này viết tôi claude.md là gì
```
## Prompt 2: Planning

```
Lên plane code cli bằng go
```

## Prompt 3: Feedback on plan

```
thêm xử lý lỗi: Performance awareness — the input is ~1GB; your solution must be memory-efficient
```

## Prompt 4: Verification

```
file build phải chạy được luôn và ở dạng Unix Executable File
```

## Prompt 5: Reference check

```
đọc type của http-server ở root folder
```

## Prompt 6: Validate date column

```
cột date chưa đc validate
```

## Prompt 7: Better error logging

```
2026/03/28 18:19:36 warning: line 6: invalid clicks "964.4": strconv.ParseInt: parsing "964.4": invalid syntax thêm index là dòng bao nhiêu cột nào
```