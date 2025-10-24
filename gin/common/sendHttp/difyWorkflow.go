package sendHttp

import (
	"McpServer/common/sendHttp/types"
	"McpServer/global"
	"McpServer/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const DifyWorkflowType = "difyWorkflow"

type DifyWorkflowTHttp struct{}

var DifyWorkflowTHttpUrlMap = urlMap{
	"callWorkFlow": "/workflows/run",
}

var DifyWorkflowTHttpClient DifyWorkflowTHttp

func init() {
	registerUrl(DifyWorkflowType, DifyWorkflowTHttpUrlMap)
}
func (d *DifyWorkflowTHttp) Config(ctx context.Context, urlKey, workFlowKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	config := global.ServerConfig.Dify
	apiKey := config.DiFyWorkFlowApiKey[workFlowKey]
	fmt.Println(apiKey)
	headers["Authorization"] = "Bearer " + apiKey

	fullUrl = config.BaseUrl + urlMapping[DifyWorkflowType][urlKey]
	return
}
func (d *DifyWorkflowTHttp) Request(ctx context.Context, method int, data map[string]interface{}, urlKey, apiKey string, receiver interface{}) (err error) {
	headers, fullUrl := d.Config(ctx, urlKey, apiKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// AiScoring
//
//	@Description: 大模型给题目赋分
//	@receiver a
//	@param ctx
//	@param message
func (d *DifyWorkflowTHttp) AiScoring(ctx context.Context, questionInfo []types.AiScoreQuestion) (resp *types.AiScoreResponse, err error) {

	strParam, _ := json.Marshal(questionInfo)
	fmt.Println(string(strParam))
	var inputs = map[string]string{
		"questionInfo": string(strParam),
	}
	var param = map[string]interface{}{
		"inputs":        inputs,
		"response_mode": "blocking",
		"user":          "readboy-123",
	}

	var difyResponse = types.WorkflowResponse{}
	err = d.Request(ctx, utils.PostJson, param, "callWorkFlow", "aiScoring", &difyResponse)
	if err != nil {
		return
	}
	if difyResponse.Data.Status == "failed" {
		return nil, errors.New("请求大模型出错")
	}
	resultResp := types.AiScoreResponse{}
	content := difyResponse.Data.Outputs.Text
	err = utils.Decode1(content, &resultResp)
	if err != nil {
		return nil, err
	}

	return &resultResp, nil
}
func (d *DifyWorkflowTHttp) AiScoringV2(ctx context.Context, questionInfo []types.AiScoreQuestionV2) (resp []types.AiScoreV2ParentQuestion, err error) {
	//var apiKey = "app-CecozZLTs7R0Qt5qmSqsjipX"

	strParam, _ := json.Marshal(questionInfo)
	fmt.Println(string(strParam))
	var inputs = map[string]string{
		"questionInfo": string(strParam),
	}
	var param = map[string]interface{}{
		"inputs":        inputs,
		"response_mode": "blocking",
		"user":          "readboy-123",
	}

	var difyResponse = types.WorkflowResponse{}
	err = d.Request(ctx, utils.PostJson, param, "callWorkFlow", "aiScoring", &difyResponse)
	if err != nil {
		return
	}
	if difyResponse.Data.Status == "failed" {
		return nil, errors.New("请求大模型出错")
	}
	resultResp := make([]types.AiScoreV2ParentQuestion, 0)
	content := difyResponse.Data.Outputs.Text
	err = utils.Decode1(content, &resultResp)
	if err != nil {
		return nil, err
	}

	return resultResp, nil
}

func (d *DifyWorkflowTHttp) AiMeaningV1(ctx context.Context, Words []string) (response types.AIMakeWordResponse, err error) {
	strParam, _ := json.Marshal(Words)
	fmt.Println(string(strParam))
	var inputs = map[string]string{
		"words": string(strParam),
	}
	var param = map[string]interface{}{
		"inputs":        inputs,
		"response_mode": "blocking",
		"user":          "readboy-123",
	}

	var difyResponse = types.WorkflowResponse{}
	err = d.Request(ctx, utils.PostJson, param, "callWorkFlow", "aiMeaning", &difyResponse)
	if err != nil {
		return
	}
	if difyResponse.Data.Status == "failed" {
		return response, errors.New("请求大模型出错")
	}
	content := difyResponse.Data.Outputs.Text
	response = types.AIMakeWordResponse{}
	err = utils.Decode1(content, &response)
	if err != nil {
		return response, err
	}

	return response, nil

}

func (d *DifyWorkflowTHttp) AutoArticle(ctx context.Context, title string) (err error) {

	var inputs = map[string]string{
		"title": title,
	}
	var param = map[string]interface{}{
		"inputs":        inputs,
		"response_mode": "blocking",
		"user":          "zjs-code",
	}

	var difyResponse = types.WorkflowResponse{}
	err = d.Request(ctx, utils.PostJson, param, "callWorkFlow", "autoArticle", &difyResponse)
	if err != nil {
		return
	}
	if difyResponse.Data.Status == "failed" {
		return errors.New("请求大模型出错")
	}
	//resultResp := make([]types.AiScoreV2ParentQuestion, 0)
	//content := difyResponse.Data.Outputs.Text
	//err = utils.Decode1(content, &resultResp)
	//if err != nil {
	//	return nil, err
	//}

	return nil
}
