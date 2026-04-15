package runner

import (
	"bufio"
	"os/exec"

	restate "github.com/restatedev/sdk-go"
)

type Service struct {
}

type ExecReq struct {
	Code string `json:"code"`
}

type ExecResp struct {
	Result string `json:"result"`
}

func (Service) Exec(ctx restate.Context, req ExecReq) (ExecResp, error) {
	cmd := exec.CommandContext(ctx, "php", "artisan")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ExecResp{}, err
	}

	if err := cmd.Start(); err != nil {
		return ExecResp{}, err
	}

	result := ""

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		result += scanner.Text()
		ctx.Log().Info(scanner.Text())
	}

	if err := cmd.Wait(); err != nil {
		return ExecResp{}, err
	}

	return ExecResp{
		Result: result,
	}, nil
}

func InitService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("runner", Opts...).Handler("exec", restate.NewServiceHandler(service.Exec))
}
