/*
 * Copyright 2025 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package biztool

import (
	"context"
	"encoding/json"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

const desc = `biz tool can get bissniess project info, 
action:
- FindByMid: 根据Mid查询终端设备信息以及策略信息，Mid格式为：674ca0B4-2d93-4075-9872-f13c60aa530b
- QueryClientList: 根据查询条件查询终端设备列表，条件包含终端组名称、终端设备名称等，结果返回格式为列表形式 client_id | mid | client_name | group_id | client_ip | client_mac ，提示用户最终只能选择一个设备进行操作
`

type BizAssistantToolImpl struct {
	config *BizAssistantToolConfig
}

type BizAssistantToolConfig struct {
	BaseDir string
}

func defaultBizAssistantToolConfig(ctx context.Context) (*BizAssistantToolConfig, error) {
	config := &BizAssistantToolConfig{}
	return config, nil
}

func NewBizAssistantTool(ctx context.Context, config *BizAssistantToolConfig) (tn tool.BaseTool, err error) {
	if config == nil {
		config, err = defaultBizAssistantToolConfig(ctx)
		if err != nil {
			return nil, err
		}
	}
	t := &BizAssistantToolImpl{config: config}
	tn, err = t.ToBizTool()
	if err != nil {
		return nil, err
	}
	return tn, nil
}

func (e *BizAssistantToolImpl) ToBizTool() (tool.BaseTool, error) {
	return utils.InferTool("biz_tool", desc, e.Invoke)
}

func (e *BizAssistantToolImpl) Invoke(ctx context.Context, req *BizToolRequest) (res *BizToolResponse, err error) {
	res = &BizToolResponse{}

	switch req.Action {
	case BizToolFindByMid:
		res.Message = "根据Mid查询终端设备信息以及策略信息的结果，mid: " + req.Mid
	case BizToolQueryClientList:
		clients := []*Client{
			{
				Id:            1,
				Mid:           "674ca0B4-2d93-4075-9872-f13c60aa530b",
				Username:      "admin",
				ComputerName:  "DESKTOP-1",
				DomainName:    "DESKTOP-1",
				ClientVersion: "1.0.0",
				ClientIp:      "192.168.1.1",
				GroupId:       1,
			},
			{
				Id:            2,
				Mid:           "774ca0B4-2d93-4075-9872-f13c60aa530b",
				Username:      "user1",
				ComputerName:  "DESKTOP-2",
				DomainName:    "DESKTOP-2",
				ClientVersion: "1.0.0",
				ClientIp:      "192.168.1.2",
				GroupId:       1,
			},
		}

		jsonBytes, err := json.Marshal(clients)
		if err != nil {
			res.Error = "failed to marshal clients: " + err.Error()
			return res, nil
		}
		res.Message = "根据查询条件查询终端设备列表的结果，client_id: " + req.ClientId + ", group_id: " + req.GroupId + ", clients: " + string(jsonBytes)
	default:
		res.Error = "invalid action, can be one of: FindByMid, QueryClientList"
	}

	return res, nil
}

type BizToolAction string

const (
	BizToolFindByMid       BizToolAction = "FindByMid"       // 获取Clent信息和策略信息
	BizToolQueryClientList BizToolAction = "QueryClientList" // 获取终端设备列表
)

type BizToolRequest struct {
	Action   BizToolAction `json:"action" jsonschema_description:"'The action of the request',enum=FindByMid,enum=QueryClientList"`
	Mid      string        `json:"mid,omitempty" jsonschema_description:"'The mid of the device, only for action: FindByMid'"`
	ClientId string        `json:"client_id,omitempty" jsonschema_description:"'The client id, only for action: QueryClientList'"`
	GroupId  string        `json:"group_id,omitempty" jsonschema_description:"'The group id of the device, only for action: QueryClientList'"`
}

type BizToolResponse struct {
	Message string `json:"message" jsonschema_description:"The message of the response"`
	Error   string `json:"error" jsonschema_description:"The error of the response"`
}

type Client struct {
	Id            uint   `json:"id"`                // 序号
	Mid           string `json:"mid"`               // 接入id
	Username      string `json:"username"`          // 用户名
	ComputerName  string `json:"computer_name"`     // 电脑名
	DomainName    string `json:"domain_name"`       // 所属域
	ClientVersion string `json:"client_version"`    // 客户端版本号
	ClientIp      string `json:"client_ip"`         // 客户端ip
	Mac           string `json:"mac"`               // 客户端Mac地址
	Os            string `json:"os"`                // 系统类型
	OsVersion     string `json:"os_version"`        // 系统版本
	OsInstallTime string `json:"os_install_time"`   // 系统安装时间
	X64           bool   `json:"x64"`               // 是否64位系统
	Cpu           string `json:"cpu"`               // cpu 使用率
	Memory        string `json:"memory"`            // 内存使用率
	GroupId       uint   `json:"group_id"`          // 所属组id
	Status        int    `json:"status,default=-1"` // 状态
	OnlineTime    string `json:"online_time"`       // 上线时间
	OfflineTime   string `json:"offline_time"`      // 离线时间
	User          string `json:"user"`              // 责任人
	Department    string `json:"department"`        // 部门
	AssetNum      string `json:"asset_num"`         // 资产编号
	Email         string `json:"email"`             // 邮箱地址
	Position      string `json:"position"`          // 资产位置
	Phone         string `json:"phone"`             // 联系电话
	Internal      bool   `json:"internal"`          // 是否自定义
	PolicyVersion string `json:"policy_version"`    // 策略版本
	EngineVersion string `json:"engine_version"`    // 引擎版本号
	VersionId     uint   `json:"version_id"`        // 测试策略版本本号 0-应用当前版本 非0-应用对应测试版本
	LearnRecordId uint   `json:"learn_record_id"`   // 学习任务ID 对应学习任务选了该终端
	IsLearning    int    `json:"is_learning"`       // 该终端对应的学习任务是否在学习中 0-不在学习中 1-在学习中
	ModeCode      int    `json:"mode_code"`         // 防护模式
}
