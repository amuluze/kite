---
title: "Upload 文件上传"
description: "高级输入（inputs）可选组件 Upload 文件上传。"
---

`Upload` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/collection.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

ui.Column().Children(func() {
	inputs.Upload(inputs.UploadOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Upload` | `func Upload(opts UploadOptions) *ui.Node` | Upload renders a file drop zone with an optional browse action. Dropped files are recorded in a local list and reported through OnDrop; keyboard activation of the zone invokes OnBrowse. The node uses the core file-drop target contract so disabled zones ignore drops. |

### `UploadOptions`

UploadOptions configures an Upload drop zone.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the main drop-zone heading. |
| `Hint` | `string` | Hint describes accepted files and is shown under the heading. |
| `BrowseLabel` | `string` | BrowseLabel is the browse button label (default "Browse files"). |
| `Disabled` | `bool` | Disabled disables drops and browsing. |
| `Key` | `string` | Key optionally assigns a stable key to the drop zone and browse button. |
| `OnDrop` | `func([]string)` | OnDrop receives the dropped absolute file paths. |
| `OnBrowse` | `func()` | OnBrowse runs when the browse button or Enter/Space on the zone is activated; callers integrate a native file dialog here. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputGroup 输入框组](/components/input-group/)
- [InputNumber 数字输入框](/components/input-number/)
- [InputOTP 验证码输入](/components/input-otp/)
- [InputTag 标签输入](/components/input-tag/)
- [Autocomplete 自动补全](/components/autocomplete/)
- [Mentions 提及](/components/mentions/)
- [MultiSelect 多选](/components/multi-select/)
- [SelectGroups 分组选择](/components/select-groups/)
- [SingleSelect 单选](/components/single-select/)
- [Rate 评分](/components/rate/)
- [Toggle 切换按钮](/components/toggle/)
- [ToggleGroup / ToggleGroupMulti 切换按钮组](/components/toggle-group/)
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Questionnaire 问卷](/components/questionnaire/)
