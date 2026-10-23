# prompt

~~~
请基于 Go + Cobra + Viper 开发一个命令行目录别名跳转工具，需求如下：

1. 功能模块：
- init 子命令：交互式录入 key-value，key 是别名，value 是本地目录路径，保存到 yaml 配置文件（放在用户家目录）；录入时支持直接回车结束录入；支持 flag --overwrite，开启后覆盖同名 key
- list 子命令：读取配置，排序后打印所有 key -> 目录映射表
- goto 子命令：核心跳转命令
  - 语法：goto [key...]，支持不传参数、传单个key、传多个key，支持多个flag
  - flag：--dry-run/-d 仅打印路径不输出cd命令；--exists/-e 校验目录是否真实存在
  - 不传args时进入交互式列表选择，展示所有别名，输入序号选择
  - 选中后输出 cd "路径" 文本，而不是直接在go程序内chdir（子进程不能改shell目录）

2. 重要约束：
- 这个工具会用 bash/zsh 的 shell function 包装调用，shell function 里面使用 $@ 透传所有参数和flag，所以程序必须完整支持透传多个位置参数args、多个flags，不能丢失参数
- 注意：输出cd命令使用带引号的格式，兼容路径包含空格的场景
- 多个key传入时，会依次输出多条cd，最终shell只会停留在最后一个目录，不需要额外做阻断，保留这个行为并在注释说明
- 使用 viper 读写yaml配置，配置文件固定在用户home目录 gopath.yaml
- 代码规范：分cmd包组织cobra命令，root.go、init.go、list.go、goto.go，main.go入口；增加配置加载公共函数
- 增加 cobra 参数校验规则：goto子命令最少0个参数，支持交互式模式

3. 额外说明：
给我完整可编译代码，附带 go.mod，同时给我对应的 shell function 脚本（写入 .bashrc/.zshrc），并且写清楚编译、安装、使用示例，说明shell包装后args和flag都可以正常透传。

项目是我个人使用 test 可以相对简单，验证只验证主要功能
~~~
