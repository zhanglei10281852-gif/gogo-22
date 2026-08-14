package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"cbamcalc/internal/config"
	"cbamcalc/internal/declaration"
	"cbamcalc/internal/engine"
	"cbamcalc/internal/report"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("cbamcalc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "配置文件路径 (JSON) [必填]")
	declPath := flags.String("declarations", "", "进口申报清单路径 (CSV 或 JSON) [必填]")
	format := flags.String("format", "text", "输出格式: text 或 json")
	strict := flags.Bool("strict", false, "严格模式：关键数据缺失时以非零退出码退出")
	output := flags.String("output", "", "输出文件路径 (默认输出到标准输出)")

	flags.StringVar(configPath, "c", "", "配置文件路径 (JSON) [必填] (短格式)")
	flags.StringVar(declPath, "d", "", "进口申报清单路径 (CSV 或 JSON) [必填] (短格式)")
	flags.StringVar(output, "o", "", "输出文件路径 (短格式)")
	flags.BoolVar(strict, "s", false, "严格模式 (短格式)")

	flags.Usage = func() {
		fmt.Fprintln(stderr, "CBAMcalc - 欧盟碳边境调节机制(CBAM)合规碳关税离线计算器")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "用法: cbamcalc --config <config.json> --declarations <declarations.(csv|json)> [选项]")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "选项:")
		flags.PrintDefaults()
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "示例:")
		fmt.Fprintln(stderr, "  cbamcalc -c examples/config.json -d examples/declarations.csv")
		fmt.Fprintln(stderr, "  cbamcalc -c cfg.json -d decl.json --format json --strict -o result.json")
	}

	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" || *declPath == "" {
		flags.Usage()
		return 2
	}

	fmtFlag := report.FormatText
	switch *format {
	case "json", "JSON":
		fmtFlag = report.FormatJSON
	case "text", "TEXT", "":
		fmtFlag = report.FormatText
	default:
		fmt.Fprintf(stderr, "错误: 不支持的格式 %q, 请使用 text 或 json\n", *format)
		return 2
	}

	cfg, err := config.LoadFromFile(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "配置文件加载失败: %v\n", err)
		return 1
	}

	pr, err := declaration.LoadFromFile(*declPath, *strict)
	if err != nil {
		fmt.Fprintf(stderr, "申报清单加载失败: %v\n", err)
		return 1
	}

	eng := engine.NewEngine(cfg, *strict)
	result, err := eng.Calculate(pr)
	if err != nil {
		fmt.Fprintf(stderr, "计算错误: %v\n", err)
		if *strict {
			return 1
		}
	}
	if *strict && (len(result.Errors) > 0 || result.HasFatalError) {
		return 1
	}

	out := stdout
	var outputFile *os.File
	if *output != "" {
		outputFile, err = os.Create(*output)
		if err != nil {
			fmt.Fprintf(stderr, "创建输出文件失败: %v\n", err)
			return 1
		}
		out = outputFile
	}

	if err := report.Render(out, result, cfg, fmtFlag); err != nil {
		if outputFile != nil {
			_ = outputFile.Close()
		}
		fmt.Fprintf(stderr, "渲染报告失败: %v\n", err)
		return 1
	}
	if outputFile != nil {
		if err := outputFile.Close(); err != nil {
			fmt.Fprintf(stderr, "关闭输出文件失败: %v\n", err)
			return 1
		}
	}
	return 0
}
