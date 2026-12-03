# yudao-module-mojing 接口文档（从 Knife4j 全量导出拆分）

本文档仅包含 **`ruoyi-vue-pro/yudao-module-mojing`** 模块内 Controller 的 **`@Tag`** 分组，与 `all.md` 中一级标题 `# …` 名称逐项对齐；**不包含**：会员、基础设施上传、肌肤日记（`yudao-module-skin-diary`）、以及本模块内的 **管理后台** Tag。

---

## Base URL（与小程序 `request.ts` 一致）

- **Base URL**：见 `miniprogram/config/api.ts` 的 `HTTP_BASE_URL_REMOTE` / `resolveHttpBaseUrl()`（当前默认 **`https://www.onrunlab.com/mojing`**，无尾斜杠）。
- **App API 前缀**：**`/app-api`**。
- **完整 URL**：`Base URL` + `/app-api` + 各接口在文档中的路径（已含 `/app-api/...` 前缀的可直接拼在 Base URL 后）。

Knife4j 导出头部的 **HOST**（如 `http://127.0.0.1:48080`）仅为导出时所连环境，**不是**小程序线上 Base URL。

### 本文件包含的 Tag 列表

- `Agent - 设备指令下发`
- `Agent - 转发接口（临时）`
- `内部 - 深度报告写入`
- `小程序 - 对话管理`
- `小程序 - 深度分析`
- `小程序 - 深度报告`
- `小程序 - 游客对话管理`
- `小程序 - 设备照片`
- `小程序 - 设备管理`
- `火山引擎 - 凭证服务器`
- `火山引擎 - 回调接口`
- `硬件 - 固件管理`
- `硬件设备 - License 激活`
- `硬件设备 - 接口`
- `硬件设备 - 注册`
- `设备拍照 - 后端接收上传（临时）`
- `魔镜 APP - 认证`

---

# 小程序 - 深度报告


## 标记报告已读


**接口地址**:`/app-api/report/{reportId}/read`


**请求方式**:`PUT`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportId|报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 获取报告聚合详情


**接口地址**:`/app-api/report/{reportId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportId|报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultReportRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ReportRespVO|ReportRespVO|
|&emsp;&emsp;reportId|报告ID|string||
|&emsp;&emsp;sessionId|关联会话ID|string||
|&emsp;&emsp;summary|报告摘要|string||
|&emsp;&emsp;readStatus|已读状态：0-未读 1-已读|integer(int32)||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;statusSummary|各表写入状态摘要|object||
|&emsp;&emsp;pageData|聚合后的前端 pageData|object||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"reportId": "rpt_xxx",
		"sessionId": "sess_xxx",
		"summary": "你的肌肤五维能量整体在线...",
		"readStatus": 0,
		"createTime": "",
		"statusSummary": {},
		"pageData": {}
	}
}
```


## 获取报告列表（最新在前）


**接口地址**:`/app-api/report/list`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|limit|最大条数，默认20|query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultListReportSimpleVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||array|ReportSimpleVO|
|&emsp;&emsp;reportId|报告ID|string||
|&emsp;&emsp;summary|报告摘要|string||
|&emsp;&emsp;readStatus|已读状态：0-未读 1-已读|integer(int32)||
|&emsp;&emsp;createTime|创建时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": [
		{
			"reportId": "rpt_xxx",
			"summary": "你的肌肤五维能量整体在线...",
			"readStatus": 0,
			"createTime": ""
		}
	]
}
```


## 获取最新未读报告（用于弹窗）


**接口地址**:`/app-api/report/latest`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultReportSimpleVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ReportSimpleVO|ReportSimpleVO|
|&emsp;&emsp;reportId|报告ID|string||
|&emsp;&emsp;summary|报告摘要|string||
|&emsp;&emsp;readStatus|已读状态：0-未读 1-已读|integer(int32)||
|&emsp;&emsp;createTime|创建时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"reportId": "rpt_xxx",
		"summary": "你的肌肤五维能量整体在线...",
		"readStatus": 0,
		"createTime": ""
	}
}
```


## 根据 sessionId 获取最新报告聚合详情


**接口地址**:`/app-api/report/latest-by-session`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId|会话ID|query|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultReportRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ReportRespVO|ReportRespVO|
|&emsp;&emsp;reportId|报告ID|string||
|&emsp;&emsp;sessionId|关联会话ID|string||
|&emsp;&emsp;summary|报告摘要|string||
|&emsp;&emsp;readStatus|已读状态：0-未读 1-已读|integer(int32)||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;statusSummary|各表写入状态摘要|object||
|&emsp;&emsp;pageData|聚合后的前端 pageData|object||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"reportId": "rpt_xxx",
		"sessionId": "sess_xxx",
		"summary": "你的肌肤五维能量整体在线...",
		"readStatus": 0,
		"createTime": "",
		"statusSummary": {},
		"pageData": {}
	}
}
```


# 火山引擎 - 凭证服务器


## 临时测试 - 获取凭证（免鉴权，默认 test001，可指定 deviceCode）


**接口地址**:`/app-api/volc/credential/test-get`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceCode||query|false|string||
|audioCodec||query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultVolcCredentialRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||VolcCredentialRespVO|VolcCredentialRespVO|
|&emsp;&emsp;token|Token 凭证|string||
|&emsp;&emsp;expiresAt|Token 过期时间|string(date-time)||
|&emsp;&emsp;roomId|Room ID（可选，如果已分配）|string||
|&emsp;&emsp;userId|User ID（用户ID，基于设备ID生成）|string||
|&emsp;&emsp;appId|App ID|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
		"expiresAt": "",
		"roomId": "room_123456",
		"userId": "user_1",
		"appId": "app_123456"
	}
}
```


## VolcCredential_testGetCredentialHead


**接口地址**:`/app-api/volc/credential/test-get`


**请求方式**:`HEAD`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 刷新凭证（硬件调用）


**接口地址**:`/app-api/volc/credential/refresh`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>需携带 X-Device-Code 和 Authorization: Bearer {token}。</p>



**请求示例**:


```javascript
{
  "deviceCode": "mock_device",
  "currentToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "audioCodec": "OPUS"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volcCredentialReqVO|火山引擎 - 凭证请求|body|true|VolcCredentialReqVO|VolcCredentialReqVO|
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;currentToken|当前 token（刷新凭证时使用，可选）||false|string||
|&emsp;&emsp;audioCodec|音频编解码器（可选），默认 OPUS。可选值：OPUS, G711A, G711U 等||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultVolcCredentialRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||VolcCredentialRespVO|VolcCredentialRespVO|
|&emsp;&emsp;token|Token 凭证|string||
|&emsp;&emsp;expiresAt|Token 过期时间|string(date-time)||
|&emsp;&emsp;roomId|Room ID（可选，如果已分配）|string||
|&emsp;&emsp;userId|User ID（用户ID，基于设备ID生成）|string||
|&emsp;&emsp;appId|App ID|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
		"expiresAt": "",
		"roomId": "room_123456",
		"userId": "user_1",
		"appId": "app_123456"
	}
}
```


## 获取凭证（硬件调用）


**接口地址**:`/app-api/volc/credential/get`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>需携带 X-Device-Code 和 Authorization: Bearer {token}。Room ID 格式固定为：RTC_H264_{AUDIO_TYPE}_{deviceId}。</p>



**请求示例**:


```javascript
{
  "deviceCode": "mock_device",
  "currentToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "audioCodec": "OPUS"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volcCredentialReqVO|火山引擎 - 凭证请求|body|true|VolcCredentialReqVO|VolcCredentialReqVO|
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;currentToken|当前 token（刷新凭证时使用，可选）||false|string||
|&emsp;&emsp;audioCodec|音频编解码器（可选），默认 OPUS。可选值：OPUS, G711A, G711U 等||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultVolcCredentialRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||VolcCredentialRespVO|VolcCredentialRespVO|
|&emsp;&emsp;token|Token 凭证|string||
|&emsp;&emsp;expiresAt|Token 过期时间|string(date-time)||
|&emsp;&emsp;roomId|Room ID（可选，如果已分配）|string||
|&emsp;&emsp;userId|User ID（用户ID，基于设备ID生成）|string||
|&emsp;&emsp;appId|App ID|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
		"expiresAt": "",
		"roomId": "room_123456",
		"userId": "user_1",
		"appId": "app_123456"
	}
}
```


# 火山引擎 - 回调接口


## 统一回调入口（智能体状态回调 + 字幕回调）


**接口地址**:`/app-api/volc/callback/{roomId}`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|roomId||path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 接收Function Calling回调（火山引擎回调）


**接口地址**:`/app-api/volc/callback/{roomId}/fc`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|roomId||path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 状态回调健康检查（火山引擎验证接口可用性）


**接口地址**:`/app-api/volc/callback/status`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 接收状态回调（控制台配置）


**接口地址**:`/app-api/volc/callback/status`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "AppId": "661e****543cf",
  "BusinessId": "biz1",
  "RoomId": "room1",
  "TaskId": "task1",
  "UserID": "user1",
  "RoundID": 0,
  "EventTime": "2025-12-25T13:37:14+08:00",
  "EventType": "VoiceChat",
  "RunStage": "llmOutput",
  "ErrorInfo": {
    "errorcode": 0,
    "reason": ""
  },
  "EventId": "123456",
  "Version": "2020-12-01",
  "Nonce": "aaBc",
  "Signature": "1c7200723842eff514b65fc3f065597432bbb4249e10d33db79b3853d05f3691",
  "EventData": "{\"RoomId\":\"room1\",\"Timestamp\":1679383924691}"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volcStatusCallbackReqVO|火山引擎 - 状态回调请求（控制台配置）|body|true|VolcStatusCallbackReqVO|VolcStatusCallbackReqVO|
|&emsp;&emsp;AppId|音视频应用的唯一标识||false|string||
|&emsp;&emsp;BusinessId|业务标识||false|string||
|&emsp;&emsp;RoomId|房间ID，房间的唯一标识||false|string||
|&emsp;&emsp;TaskId|智能体任务ID||false|string||
|&emsp;&emsp;UserID|说话人UserId||false|string||
|&emsp;&emsp;RoundID|对话轮次（从0开始）||false|integer(int64)||
|&emsp;&emsp;EventTime|事件发生时间（ISO 8601格式字符串）||false|string||
|&emsp;&emsp;EventType|事件类型名称：VoiceChat=智能体对话事件，UserJoinRoom=用户加入房间，UserLeaveRoom=用户离开房间,可用值:VoiceChat,UserJoinRoom,UserLeaveRoom||false|string||
|&emsp;&emsp;RunStage|状态详情,可用值:taskStart,taskStop,beginAsking,asrFinish,llmOutput,answerStart,answerFinish,interrupted,reasoningStart,asr,llm,tts,preParamCheck||false|string||
|&emsp;&emsp;ErrorInfo|||false|ErrorInfo|ErrorInfo|
|&emsp;&emsp;&emsp;&emsp;errorcode|||false|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;reason|||false|string||
|&emsp;&emsp;EventId|事件ID（用于去重）||false|string||
|&emsp;&emsp;Version|版本号||false|string||
|&emsp;&emsp;Nonce|随机数||false|string||
|&emsp;&emsp;Signature|签名（用于验证回调来源）||false|string||
|&emsp;&emsp;EventData|事件数据（JSON字符串）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


# 内部 - 深度报告写入


## 慢模型结果写入-更新


**接口地址**:`/app-api/report/internal/slow-model/upsert`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "reportId": "rpt_xxx",
  "userId": 0,
  "sessionId": "sess_xxx",
  "status": "done",
  "traceId": "trace_xxx",
  "modelName": "",
  "modelVersion": "",
  "strategyVersion": "",
  "summary": "",
  "payload": {},
  "rawPayload": {}
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportUpsertReqVO|内部写入接口请求体|body|true|ReportUpsertReqVO|ReportUpsertReqVO|
|&emsp;&emsp;reportId|报告ID（慢模型接口不传，后端自动生成；深度分析/agent接口仍需传入）||false|string||
|&emsp;&emsp;userId|用户ID||true|integer(int64)||
|&emsp;&emsp;sessionId|关联会话ID||false|string||
|&emsp;&emsp;status|写入完成状态,可用值:pending,done,error||false|string||
|&emsp;&emsp;traceId|链路追踪ID||false|string||
|&emsp;&emsp;modelName|慢模型名称（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;modelVersion|慢模型版本（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;strategyVersion|深度分析策略版本（仅 deep-analysis 接口使用）||false|string||
|&emsp;&emsp;summary|报告摘要，可选，非空时覆盖当前摘要（仅 slow-model 接口生效）||false|string||
|&emsp;&emsp;payload|各 Tab JSON payload，key: overview_json/decode_json/secret_json/track_json；与 rawPayload 二选一||false|object||
|&emsp;&emsp;rawPayload|慢模型原始大 JSON，支持对象或单元素数组；仅 slow-model 接口使用，与 payload 二选一||false|object||
|X-Deep-Report-Token||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 深度分析结果写入-更新


**接口地址**:`/app-api/report/internal/deep-analysis/upsert`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "reportId": "rpt_xxx",
  "userId": 0,
  "sessionId": "sess_xxx",
  "status": "done",
  "traceId": "trace_xxx",
  "modelName": "",
  "modelVersion": "",
  "strategyVersion": "",
  "summary": "",
  "payload": {},
  "rawPayload": {}
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportUpsertReqVO|内部写入接口请求体|body|true|ReportUpsertReqVO|ReportUpsertReqVO|
|&emsp;&emsp;reportId|报告ID（慢模型接口不传，后端自动生成；深度分析/agent接口仍需传入）||false|string||
|&emsp;&emsp;userId|用户ID||true|integer(int64)||
|&emsp;&emsp;sessionId|关联会话ID||false|string||
|&emsp;&emsp;status|写入完成状态,可用值:pending,done,error||false|string||
|&emsp;&emsp;traceId|链路追踪ID||false|string||
|&emsp;&emsp;modelName|慢模型名称（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;modelVersion|慢模型版本（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;strategyVersion|深度分析策略版本（仅 deep-analysis 接口使用）||false|string||
|&emsp;&emsp;summary|报告摘要，可选，非空时覆盖当前摘要（仅 slow-model 接口生效）||false|string||
|&emsp;&emsp;payload|各 Tab JSON payload，key: overview_json/decode_json/secret_json/track_json；与 rawPayload 二选一||false|object||
|&emsp;&emsp;rawPayload|慢模型原始大 JSON，支持对象或单元素数组；仅 slow-model 接口使用，与 payload 二选一||false|object||
|X-Deep-Report-Token||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## Agent业务字段写入-更新


**接口地址**:`/app-api/report/internal/agent-fields/upsert`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "reportId": "rpt_xxx",
  "userId": 0,
  "sessionId": "sess_xxx",
  "status": "done",
  "traceId": "trace_xxx",
  "modelName": "",
  "modelVersion": "",
  "strategyVersion": "",
  "summary": "",
  "payload": {},
  "rawPayload": {}
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportUpsertReqVO|内部写入接口请求体|body|true|ReportUpsertReqVO|ReportUpsertReqVO|
|&emsp;&emsp;reportId|报告ID（慢模型接口不传，后端自动生成；深度分析/agent接口仍需传入）||false|string||
|&emsp;&emsp;userId|用户ID||true|integer(int64)||
|&emsp;&emsp;sessionId|关联会话ID||false|string||
|&emsp;&emsp;status|写入完成状态,可用值:pending,done,error||false|string||
|&emsp;&emsp;traceId|链路追踪ID||false|string||
|&emsp;&emsp;modelName|慢模型名称（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;modelVersion|慢模型版本（仅 slow-model 接口使用）||false|string||
|&emsp;&emsp;strategyVersion|深度分析策略版本（仅 deep-analysis 接口使用）||false|string||
|&emsp;&emsp;summary|报告摘要，可选，非空时覆盖当前摘要（仅 slow-model 接口生效）||false|string||
|&emsp;&emsp;payload|各 Tab JSON payload，key: overview_json/decode_json/secret_json/track_json；与 rawPayload 二选一||false|object||
|&emsp;&emsp;rawPayload|慢模型原始大 JSON，支持对象或单元素数组；仅 slow-model 接口使用，与 payload 二选一||false|object||
|X-Deep-Report-Token||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 直接触发 agent 字段重新生成


**接口地址**:`/app-api/report/internal/agent-fields/generate`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|reportId||query|true|string||
|X-Deep-Report-Token||header|false|string||
|userId||query|false|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 根据用户愿望生成 Agent 业务字段


**接口地址**:`/app-api/report/internal/agent-fields/generate-with-wishes`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "reportId": "",
  "userId": 0,
  "sessionId": "",
  "userWishes": []
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|agentFieldGenerateReqVO|Agent 业务字段生成请求|body|true|AgentFieldGenerateReqVO|AgentFieldGenerateReqVO|
|&emsp;&emsp;reportId|报告唯一标识||true|string||
|&emsp;&emsp;userId|用户ID||true|integer(int64)||
|&emsp;&emsp;sessionId|关联会话ID||false|string||
|&emsp;&emsp;userWishes|用户愿望标签列表（如：["成为大美女", "拥有水嫩好皮肤"]）||true|array|string|
|X-Deep-Report-Token||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


# 硬件 - 固件管理


## 下载差分包（已废弃，请使用全量升级接口）


**接口地址**:`/app-api/mojing/firmware/patch/download`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>差分包接口暂不启用，当前全量升级方案请使用 /download/{version} 接口</p>



**请求示例**:


```javascript
{
  "fromVersion": "v1.0.0",
  "toVersion": "v1.0.1"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|patchDownloadReqVO|硬件 - 差分包下载请求|body|true|PatchDownloadReqVO|PatchDownloadReqVO|
|&emsp;&emsp;fromVersion|源版本号||true|string||
|&emsp;&emsp;toVersion|目标版本号||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 查询最新固件版本信息（设备轮询用）


**接口地址**:`/app-api/mojing/firmware/latest`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>设备可通过此接口主动查询最新固件版本，也可依赖 MQTT 推送。返回 versionCode、versionName、description、downloadUrl、fileMd5、fileSize。如果当前没有任何固件，返回 null data。</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultFirmwareLatestRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||FirmwareLatestRespVO|FirmwareLatestRespVO|
|&emsp;&emsp;versionCode|版本码（整数，用于设备内部版本比较）|integer(int64)||
|&emsp;&emsp;versionName|版本名（人类可读）|string||
|&emsp;&emsp;description|版本描述|string||
|&emsp;&emsp;downloadUrl|固件下载 URL（设备通过此地址下载完整固件 tar 包）|string||
|&emsp;&emsp;fileMd5|文件 MD5（设备下载后用于完整性校验）|string||
|&emsp;&emsp;fileSize|文件大小（字节）|integer(int64)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"versionCode": 3,
		"versionName": "v1.0.0",
		"description": "",
		"downloadUrl": "http://127.0.0.1:48080/app-api/mojing/firmware/download/v1.0.0",
		"fileMd5": "",
		"fileSize": 0
	}
}
```


## 下载固件文件（重定向到 TOS 预签名 URL 或平台代理）


**接口地址**:`/app-api/mojing/firmware/download/{version}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>设备通过 MQTT 或 /latest 接口获取到 downloadUrl（TOS 预签名链接）后，可直接请求该 URL 下载。若请求本接口 /download/{version}，将 302 重定向到 TOS 预签名 URL（或平台代理流），实现下载。</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|version|版本名，如 v1.0.0|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


# 魔镜 APP - 认证


## 微信小程序一键登录（自动注册）


**接口地址**:`/app-api/mojing/auth/weixin-mini-app-login`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "phoneCode": "hello",
  "loginCode": "word",
  "state": "9b2ffbc1-7425-4155-9894-9d5c08541d62"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|mojingAuthWeixinMiniAppLoginReqVO|魔镜 APP - 微信小程序一键登录 Request VO|body|true|MojingAuthWeixinMiniAppLoginReqVO|MojingAuthWeixinMiniAppLoginReqVO|
|&emsp;&emsp;phoneCode|手机 code，小程序通过 wx.getPhoneNumber 方法获得||true|string||
|&emsp;&emsp;loginCode|登录 code，小程序通过 wx.login 方法获得||true|string||
|&emsp;&emsp;state|state||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMojingAuthLoginRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MojingAuthLoginRespVO|MojingAuthLoginRespVO|
|&emsp;&emsp;userId|用户编号|integer(int64)||
|&emsp;&emsp;accessToken|访问令牌|string||
|&emsp;&emsp;refreshToken|刷新令牌|string||
|&emsp;&emsp;expiresTime|过期时间|string(date-time)||
|&emsp;&emsp;openid|社交用户 openid|string||
|&emsp;&emsp;idCode|用户ID码|string||
|&emsp;&emsp;infoCompleted|是否完善信息|boolean||
|&emsp;&emsp;isGuest|是否游客|boolean||
|&emsp;&emsp;nickname|用户昵称|string||
|&emsp;&emsp;avatar|用户头像|string||
|&emsp;&emsp;mobile|手机号|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"userId": 1024,
		"accessToken": "happy",
		"refreshToken": "nice",
		"expiresTime": "",
		"openid": "qq768",
		"idCode": "MJ12345678",
		"infoCompleted": true,
		"isGuest": false,
		"nickname": "张三",
		"avatar": "https://xxx.com/avatar.jpg",
		"mobile": "15601691300"
	}
}
```


## 手机号注册


**接口地址**:`/app-api/mojing/auth/register-by-mobile`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "mobile": "15601691300",
  "code": "1024",
  "password": "buzhidao"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|mojingAuthRegisterByMobileReqVO|魔镜 APP - 手机号注册 Request VO|body|true|MojingAuthRegisterByMobileReqVO|MojingAuthRegisterByMobileReqVO|
|&emsp;&emsp;mobile|手机号||true|string||
|&emsp;&emsp;code|手机验证码||true|string||
|&emsp;&emsp;password|密码||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMojingAuthLoginRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MojingAuthLoginRespVO|MojingAuthLoginRespVO|
|&emsp;&emsp;userId|用户编号|integer(int64)||
|&emsp;&emsp;accessToken|访问令牌|string||
|&emsp;&emsp;refreshToken|刷新令牌|string||
|&emsp;&emsp;expiresTime|过期时间|string(date-time)||
|&emsp;&emsp;openid|社交用户 openid|string||
|&emsp;&emsp;idCode|用户ID码|string||
|&emsp;&emsp;infoCompleted|是否完善信息|boolean||
|&emsp;&emsp;isGuest|是否游客|boolean||
|&emsp;&emsp;nickname|用户昵称|string||
|&emsp;&emsp;avatar|用户头像|string||
|&emsp;&emsp;mobile|手机号|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"userId": 1024,
		"accessToken": "happy",
		"refreshToken": "nice",
		"expiresTime": "",
		"openid": "qq768",
		"idCode": "MJ12345678",
		"infoCompleted": true,
		"isGuest": false,
		"nickname": "张三",
		"avatar": "https://xxx.com/avatar.jpg",
		"mobile": "15601691300"
	}
}
```


## 短信验证码登录（自动注册）


**接口地址**:`/app-api/mojing/auth/login-by-sms`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "mobile": "15601691300",
  "code": "1024"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|mojingAuthLoginBySmsReqVO|魔镜 APP - 短信验证码登录 Request VO（自动注册）|body|true|MojingAuthLoginBySmsReqVO|MojingAuthLoginBySmsReqVO|
|&emsp;&emsp;mobile|手机号||true|string||
|&emsp;&emsp;code|手机验证码||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMojingAuthLoginRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MojingAuthLoginRespVO|MojingAuthLoginRespVO|
|&emsp;&emsp;userId|用户编号|integer(int64)||
|&emsp;&emsp;accessToken|访问令牌|string||
|&emsp;&emsp;refreshToken|刷新令牌|string||
|&emsp;&emsp;expiresTime|过期时间|string(date-time)||
|&emsp;&emsp;openid|社交用户 openid|string||
|&emsp;&emsp;idCode|用户ID码|string||
|&emsp;&emsp;infoCompleted|是否完善信息|boolean||
|&emsp;&emsp;isGuest|是否游客|boolean||
|&emsp;&emsp;nickname|用户昵称|string||
|&emsp;&emsp;avatar|用户头像|string||
|&emsp;&emsp;mobile|手机号|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"userId": 1024,
		"accessToken": "happy",
		"refreshToken": "nice",
		"expiresTime": "",
		"openid": "qq768",
		"idCode": "MJ12345678",
		"infoCompleted": true,
		"isGuest": false,
		"nickname": "张三",
		"avatar": "https://xxx.com/avatar.jpg",
		"mobile": "15601691300"
	}
}
```


## 手机号登录


**接口地址**:`/app-api/mojing/auth/login-by-mobile`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "mobile": "15601691300",
  "password": "buzhidao"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|mojingAuthLoginByMobileReqVO|魔镜 APP - 手机号登录 Request VO|body|true|MojingAuthLoginByMobileReqVO|MojingAuthLoginByMobileReqVO|
|&emsp;&emsp;mobile|手机号||true|string||
|&emsp;&emsp;password|密码||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMojingAuthLoginRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MojingAuthLoginRespVO|MojingAuthLoginRespVO|
|&emsp;&emsp;userId|用户编号|integer(int64)||
|&emsp;&emsp;accessToken|访问令牌|string||
|&emsp;&emsp;refreshToken|刷新令牌|string||
|&emsp;&emsp;expiresTime|过期时间|string(date-time)||
|&emsp;&emsp;openid|社交用户 openid|string||
|&emsp;&emsp;idCode|用户ID码|string||
|&emsp;&emsp;infoCompleted|是否完善信息|boolean||
|&emsp;&emsp;isGuest|是否游客|boolean||
|&emsp;&emsp;nickname|用户昵称|string||
|&emsp;&emsp;avatar|用户头像|string||
|&emsp;&emsp;mobile|手机号|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"userId": 1024,
		"accessToken": "happy",
		"refreshToken": "nice",
		"expiresTime": "",
		"openid": "qq768",
		"idCode": "MJ12345678",
		"infoCompleted": true,
		"isGuest": false,
		"nickname": "张三",
		"avatar": "https://xxx.com/avatar.jpg",
		"mobile": "15601691300"
	}
}
```


# 硬件设备 - 接口


## 测试 - 控制设备（无需登录，跳过绑定验证）


**接口地址**:`/app-api/hardware/test/control`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceCode": "test001",
  "command": "capture_photo",
  "params": {
    "quality": "medium"
  }
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|testDeviceControlReqVO|测试 - 设备控制请求（使用 deviceCode）|body|true|TestDeviceControlReqVO|TestDeviceControlReqVO|
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;command|命令||true|string||
|&emsp;&emsp;params|命令参数||false|object||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 硬件状态上报


**接口地址**:`/app-api/hardware/status/report`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>硬件设备上报状态信息（在线状态、电量、信号强度、固件版本等）</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceCode|设备编码|query|true|string||
|status|设备状态：0-离线，1-在线|query|false|integer(int32)||
|batteryLevel|电量（0-100）|query|false|integer(int32)||
|signalStrength|信号强度（0-100）|query|false|integer(int32)||
|firmwareVersion|固件版本|query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 硬件主动触发拍照


**接口地址**:`/app-api/hardware/photo/trigger`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>与 POST /app-api/agent/device/command 中 command=capture_photo 等价；需传 deviceId 或 deviceCode。</p>



**请求示例**:


```javascript
{
  "deviceId": 19,
  "deviceCode": "MJ-00000001",
  "quality": "medium",
  "userId": 10086,
  "deviceIdOrDeviceCodePresent": true
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|hardwareCapturePhotoReqVO|硬件 - 拍照请求|body|true|HardwareCapturePhotoReqVO|HardwareCapturePhotoReqVO|
|&emsp;&emsp;deviceId|设备数据库主键（与 deviceCode 至少传一个）||false|integer(int64)||
|&emsp;&emsp;deviceCode|设备编码（与 deviceId 至少传一个）||false|string||
|&emsp;&emsp;quality|图片质量（low/medium/high）||false|string||
|&emsp;&emsp;userId|用户ID（可选，如果有绑定用户；capture 接口用）||false|integer(int64)||
|&emsp;&emsp;deviceIdOrDeviceCodePresent|||false|boolean||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 硬件主动拍照


**接口地址**:`/app-api/hardware/photo/capture`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>硬件触发主动拍照，返回火山TOS预签名上传地址。后端会异步通过MQTT下发拍照指令。</p>



**请求示例**:


```javascript
{
  "deviceId": 19,
  "deviceCode": "MJ-00000001",
  "quality": "medium",
  "userId": 10086,
  "deviceIdOrDeviceCodePresent": true
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|hardwareCapturePhotoReqVO|硬件 - 拍照请求|body|true|HardwareCapturePhotoReqVO|HardwareCapturePhotoReqVO|
|&emsp;&emsp;deviceId|设备数据库主键（与 deviceCode 至少传一个）||false|integer(int64)||
|&emsp;&emsp;deviceCode|设备编码（与 deviceId 至少传一个）||false|string||
|&emsp;&emsp;quality|图片质量（low/medium/high）||false|string||
|&emsp;&emsp;userId|用户ID（可选，如果有绑定用户；capture 接口用）||false|integer(int64)||
|&emsp;&emsp;deviceIdOrDeviceCodePresent|||false|boolean||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultHardwareCapturePhotoRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||HardwareCapturePhotoRespVO|HardwareCapturePhotoRespVO|
|&emsp;&emsp;photoId|照片唯一标识|string||
|&emsp;&emsp;uploadUrl|火山TOS预签名上传地址（硬件通过PUT上传图片）|string||
|&emsp;&emsp;expiresAt|上传地址过期时间戳（毫秒）|integer(int64)||
|&emsp;&emsp;commandId|MQTT指令ID（用于追踪指令执行）|string||
|&emsp;&emsp;quality|图片质量|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"photoId": "photo_1_1704336000000_a1b2c3",
		"uploadUrl": "",
		"expiresAt": 1704336600000,
		"commandId": "cmd_1_1704336000000_abc12345",
		"quality": "medium"
	}
}
```


## 上传图片（硬件拍照上传）


**接口地址**:`/app-api/hardware/image/upload`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>接收硬件拍照后上传的图片，立即返回。分析编排由 Agent 侧完成。</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceId|设备ID（可选）|query|false|integer(int64)||
|deviceCode|设备编码（可选，优先级低于 deviceId）|query|false|string||
|roomId|房间ID（可选，用于关联火山引擎房间）|query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 硬件绑定设备


**接口地址**:`/app-api/hardware/bind`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>魔镜联网后调用：校验 userId、deviceCode 与 deviceSecret（mqtt_device_secret 或配置的 fallback-api-secret）后建立用户与设备绑定关系</p>



**请求示例**:


```javascript
{
  "userId": 1024,
  "deviceCode": "DEV001",
  "deviceSecret": "",
  "deviceName": "客厅魔镜"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|hardwareDeviceBindReqVO|硬件 - 设备绑定请求（需设备密钥）|body|true|HardwareDeviceBindReqVO|HardwareDeviceBindReqVO|
|&emsp;&emsp;userId|会员用户 ID（小程序用户）||true|integer(int64)||
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;deviceSecret|设备绑定密钥（须与 mqtt_device_secret 或服务端 fallback-api-secret 一致）||true|string||
|&emsp;&emsp;deviceName|设备别名（可选）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 测试 - 获取设备状态（无需登录）


**接口地址**:`/app-api/hardware/test/status`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceId||query|true|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultDeviceStatusRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||DeviceStatusRespVO|DeviceStatusRespVO|
|&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;deviceName|设备名称|string||
|&emsp;&emsp;status|设备状态：0-离线，1-在线|integer(int32)||
|&emsp;&emsp;batteryLevel|电量（0-100）|integer(int32)||
|&emsp;&emsp;signalStrength|信号强度（0-100）|integer(int32)||
|&emsp;&emsp;firmwareVersion|固件版本|string||
|&emsp;&emsp;lastConnectTime|最后连接时间|string(date-time)||
|&emsp;&emsp;mqttStatus|MQTT连接状态：0-未连接, 1-已连接, 2-连接异常|integer(int32)||
|&emsp;&emsp;lastMqttMessageTime|最后MQTT消息时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"deviceId": 1,
		"deviceName": "魔镜设备001",
		"status": 1,
		"batteryLevel": 85,
		"signalStrength": 90,
		"firmwareVersion": "v1.2.3",
		"lastConnectTime": "",
		"mqttStatus": 1,
		"lastMqttMessageTime": ""
	}
}
```


# 小程序 - 游客对话管理


## 创建游客会话


**接口地址**:`/app-api/guest/chat/session/create`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "title": ""
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|guestChatSessionCreateReqVO|GuestChatSessionCreateReqVO|body|true|GuestChatSessionCreateReqVO|GuestChatSessionCreateReqVO|
|&emsp;&emsp;title|||false|string||
|X-Guest-Id||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatSessionCreateRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatSessionCreateRespVO|ChatSessionCreateRespVO|
|&emsp;&emsp;sessionId|会话ID|string||
|&emsp;&emsp;title|会话标题|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"sessionId": "session_123_1733046400000_a1b2c3",
		"title": "今日运势咨询"
	}
}
```


## 游客发送消息（SSE 流式返回）


**接口地址**:`/app-api/guest/chat/message/send`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "sessionId": "session_123456",
  "messageType": "text",
  "content": "哈喽哈喽，魔镜～",
  "imageUrl": "https://oss.xxx/image.png",
  "voiceUrl": "https://oss.xxx/voice.mp3",
  "voiceDuration": 15,
  "analysisId": "analysis_20260104_abc123"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|chatAgentMessageSendReqVO|ChatAgentMessageSendReqVO|body|true|ChatAgentMessageSendReqVO|ChatAgentMessageSendReqVO|
|&emsp;&emsp;sessionId|会话 ID||true|string||
|&emsp;&emsp;messageType|消息类型：text/image/voice，目前先支持 text||true|string||
|&emsp;&emsp;content|文本内容（当 messageType = text 时必填）||false|string||
|&emsp;&emsp;imageUrl|图片 URL（当 messageType = image 时使用，可选）||false|string||
|&emsp;&emsp;voiceUrl|语音 URL（当 messageType = voice 时使用）||false|string||
|&emsp;&emsp;voiceDuration|语音时长（秒）||false|integer(int32)||
|&emsp;&emsp;analysisId|分析报告 ID（可选，用于关联当前对话的分析上下文）||false|string||
|X-Guest-Id||header|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 获取游客对话历史


**接口地址**:`/app-api/guest/chat/history`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId||query|true|string||
|X-Guest-Id||header|false|string||
|pageNo||query|false|integer(int32)||
|pageSize||query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatHistoryRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatHistoryRespVO|ChatHistoryRespVO|
|&emsp;&emsp;total|消息总数|integer(int64)||
|&emsp;&emsp;list|消息列表|array|ChatMessageVO|
|&emsp;&emsp;&emsp;&emsp;messageId|消息ID|string||
|&emsp;&emsp;&emsp;&emsp;senderType|发送者类型：user-用户，ai-AI|string||
|&emsp;&emsp;&emsp;&emsp;messageType|消息类型：text-文字，voice-语音，image-图片|string||
|&emsp;&emsp;&emsp;&emsp;content|消息内容|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;thumbnailUrl|缩略图URL|string||
|&emsp;&emsp;&emsp;&emsp;voiceUrl|语音URL|string||
|&emsp;&emsp;&emsp;&emsp;voiceDuration|语音时长（秒）|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;voiceText|语音转文字|string||
|&emsp;&emsp;&emsp;&emsp;width|图片宽度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;height|图片高度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;sendTime|发送时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;isStructured|是否为结构化内容（仅AI消息可能为true）|boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"total": 50,
		"list": [
			{
				"messageId": "msg_1733046400000_d4e5f6",
				"senderType": "user",
				"messageType": "text",
				"content": "你好",
				"imageUrl": "https://oss.example.com/chat/images/xxx.jpg",
				"thumbnailUrl": "https://oss.example.com/chat/images/xxx_thumb.jpg",
				"voiceUrl": "https://oss.example.com/chat/voices/xxx.mp3",
				"voiceDuration": 15,
				"voiceText": "你好，我想了解一下今天的运势",
				"width": 1920,
				"height": 1080,
				"sendTime": "",
				"isStructured": true
			}
		]
	}
}
```


# 小程序 - 设备管理


## 调大音量


**接口地址**:`/app-api/device/volume/up`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "percentage": 80,
  "step": 5
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volumeControlReqVO|小程序 - 音量控制请求|body|true|VolumeControlReqVO|VolumeControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;percentage|音量百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 设置音量


**接口地址**:`/app-api/device/volume/set`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "percentage": 80,
  "step": 5
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volumeControlReqVO|小程序 - 音量控制请求|body|true|VolumeControlReqVO|VolumeControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;percentage|音量百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 调小音量


**接口地址**:`/app-api/device/volume/down`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "percentage": 80,
  "step": 5
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|volumeControlReqVO|小程序 - 音量控制请求|body|true|VolumeControlReqVO|VolumeControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;percentage|音量百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 测试 - 控制设备（无需登录，跳过绑定验证）


**接口地址**:`/app-api/device/test/control`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceCode": "test001",
  "command": "capture_photo",
  "params": {
    "quality": "medium"
  }
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|testDeviceControlReqVO|测试 - 设备控制请求（使用 deviceCode）|body|true|TestDeviceControlReqVO|TestDeviceControlReqVO|
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;command|命令||true|string||
|&emsp;&emsp;params|命令参数||false|object||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 拍照并上传


**接口地址**:`/app-api/device/photo/capture`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "uploadUrl": "https://api.example.com/upload",
  "quality": "high"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|capturePhotoReqVO|小程序 - 拍照控制请求|body|true|CapturePhotoReqVO|CapturePhotoReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;uploadUrl|图片上传地址||true|string||
|&emsp;&emsp;quality|图片质量（low/medium/high）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 设置预设灯光模式


**接口地址**:`/app-api/device/light/preset`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "colorTempMode": "cool",
  "presetMode": "commute",
  "brightness": 80,
  "step": 10
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|lightControlReqVO|小程序 - 灯光控制请求|body|true|LightControlReqVO|LightControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;colorTempMode|色温模式（cool/warm/mixed）||false|string||
|&emsp;&emsp;presetMode|预设模式（commute/energetic/dating等）||false|string||
|&emsp;&emsp;brightness|亮度百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|亮度调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 设置色温


**接口地址**:`/app-api/device/light/color-temp`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "colorTempMode": "cool",
  "presetMode": "commute",
  "brightness": 80,
  "step": 10
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|lightControlReqVO|小程序 - 灯光控制请求|body|true|LightControlReqVO|LightControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;colorTempMode|色温模式（cool/warm/mixed）||false|string||
|&emsp;&emsp;presetMode|预设模式（commute/energetic/dating等）||false|string||
|&emsp;&emsp;brightness|亮度百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|亮度调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 调大亮度


**接口地址**:`/app-api/device/light/brightness/up`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "colorTempMode": "cool",
  "presetMode": "commute",
  "brightness": 80,
  "step": 10
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|lightControlReqVO|小程序 - 灯光控制请求|body|true|LightControlReqVO|LightControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;colorTempMode|色温模式（cool/warm/mixed）||false|string||
|&emsp;&emsp;presetMode|预设模式（commute/energetic/dating等）||false|string||
|&emsp;&emsp;brightness|亮度百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|亮度调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 设置亮度


**接口地址**:`/app-api/device/light/brightness/set`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "colorTempMode": "cool",
  "presetMode": "commute",
  "brightness": 80,
  "step": 10
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|lightControlReqVO|小程序 - 灯光控制请求|body|true|LightControlReqVO|LightControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;colorTempMode|色温模式（cool/warm/mixed）||false|string||
|&emsp;&emsp;presetMode|预设模式（commute/energetic/dating等）||false|string||
|&emsp;&emsp;brightness|亮度百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|亮度调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 调小亮度


**接口地址**:`/app-api/device/light/brightness/down`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "colorTempMode": "cool",
  "presetMode": "commute",
  "brightness": 80,
  "step": 10
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|lightControlReqVO|小程序 - 灯光控制请求|body|true|LightControlReqVO|LightControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;colorTempMode|色温模式（cool/warm/mixed）||false|string||
|&emsp;&emsp;presetMode|预设模式（commute/energetic/dating等）||false|string||
|&emsp;&emsp;brightness|亮度百分比（0-100）||false|integer(int32)||
|&emsp;&emsp;step|亮度调整步长（1-100）||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 控制设备


**接口地址**:`/app-api/device/control`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "command": "start",
  "params": {
    "mode": "auto",
    "duration": 300
  }
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceControlReqVO|小程序 - 设备控制请求|body|true|DeviceControlReqVO|DeviceControlReqVO|
|&emsp;&emsp;deviceId|设备ID||true|integer(int64)||
|&emsp;&emsp;command|命令||true|string||
|&emsp;&emsp;params|命令参数||false|object||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 扫码绑定设备


**接口地址**:`/app-api/device/bind`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceCode": "DEV001",
  "deviceName": "客厅魔镜"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceBindReqVO|小程序 - 设备绑定请求|body|true|DeviceBindReqVO|DeviceBindReqVO|
|&emsp;&emsp;deviceCode|设备编码（从二维码扫描获取）||true|string||
|&emsp;&emsp;deviceName|设备别名（可选）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


## 测试 - 获取设备状态（无需登录）


**接口地址**:`/app-api/device/test/status`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceId||query|true|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultDeviceStatusRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||DeviceStatusRespVO|DeviceStatusRespVO|
|&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;deviceName|设备名称|string||
|&emsp;&emsp;status|设备状态：0-离线，1-在线|integer(int32)||
|&emsp;&emsp;batteryLevel|电量（0-100）|integer(int32)||
|&emsp;&emsp;signalStrength|信号强度（0-100）|integer(int32)||
|&emsp;&emsp;firmwareVersion|固件版本|string||
|&emsp;&emsp;lastConnectTime|最后连接时间|string(date-time)||
|&emsp;&emsp;mqttStatus|MQTT连接状态：0-未连接, 1-已连接, 2-连接异常|integer(int32)||
|&emsp;&emsp;lastMqttMessageTime|最后MQTT消息时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"deviceId": 1,
		"deviceName": "魔镜设备001",
		"status": 1,
		"batteryLevel": 85,
		"signalStrength": 90,
		"firmwareVersion": "v1.2.3",
		"lastConnectTime": "",
		"mqttStatus": 1,
		"lastMqttMessageTime": ""
	}
}
```


## 获取设备状态


**接口地址**:`/app-api/device/status`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceId||query|true|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultDeviceStatusRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||DeviceStatusRespVO|DeviceStatusRespVO|
|&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;deviceName|设备名称|string||
|&emsp;&emsp;status|设备状态：0-离线，1-在线|integer(int32)||
|&emsp;&emsp;batteryLevel|电量（0-100）|integer(int32)||
|&emsp;&emsp;signalStrength|信号强度（0-100）|integer(int32)||
|&emsp;&emsp;firmwareVersion|固件版本|string||
|&emsp;&emsp;lastConnectTime|最后连接时间|string(date-time)||
|&emsp;&emsp;mqttStatus|MQTT连接状态：0-未连接, 1-已连接, 2-连接异常|integer(int32)||
|&emsp;&emsp;lastMqttMessageTime|最后MQTT消息时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"deviceId": 1,
		"deviceName": "魔镜设备001",
		"status": 1,
		"batteryLevel": 85,
		"signalStrength": 90,
		"firmwareVersion": "v1.2.3",
		"lastConnectTime": "",
		"mqttStatus": 1,
		"lastMqttMessageTime": ""
	}
}
```


## 获取设备列表


**接口地址**:`/app-api/device/list`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultListDeviceListRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||array|DeviceListRespVO|
|&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;deviceName|设备名称|string||
|&emsp;&emsp;deviceCode|设备编码|string||
|&emsp;&emsp;status|设备状态：0-离线，1-在线|integer(int32)||
|&emsp;&emsp;batteryLevel|电量（0-100）|integer(int32)||
|&emsp;&emsp;signalStrength|信号强度（0-100）|integer(int32)||
|&emsp;&emsp;firmwareVersion|固件版本|string||
|&emsp;&emsp;lastConnectTime|最后连接时间|string(date-time)||
|&emsp;&emsp;mqttStatus|MQTT连接状态：0-未连接, 1-已连接, 2-连接异常|integer(int32)||
|&emsp;&emsp;lastMqttMessageTime|最后MQTT消息时间|string(date-time)||
|&emsp;&emsp;bindAt|绑定时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": [
		{
			"deviceId": 1,
			"deviceName": "魔镜设备001",
			"deviceCode": "DEV001",
			"status": 1,
			"batteryLevel": 85,
			"signalStrength": 90,
			"firmwareVersion": "v1.2.3",
			"lastConnectTime": "",
			"mqttStatus": 1,
			"lastMqttMessageTime": "",
			"bindAt": ""
		}
	]
}
```


## 解绑设备


**接口地址**:`/app-api/device/unbind`


**请求方式**:`DELETE`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceId||query|true|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


# 硬件设备 - 注册


## 设备注册


**接口地址**:`/app-api/device/register`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>硬件携带 MAC 和公钥注册，获取 deviceCode 及 MQTT 凭证。已注册则返回原有信息。</p>



**请求示例**:


```javascript
{
  "hardwareFingerprint": "00:11:22:33:44:55",
  "publicKey": "",
  "registrationSecret": ""
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceRegisterReqVO|硬件设备 - 注册请求|body|true|DeviceRegisterReqVO|DeviceRegisterReqVO|
|&emsp;&emsp;hardwareFingerprint|硬件指纹（如 MAC 地址）||true|string||
|&emsp;&emsp;publicKey|RSA 公钥（PEM 或 Base64）||true|string||
|&emsp;&emsp;registrationSecret|注册密钥，需与服务器配置一致||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|201|Created|CommonResultDeviceRegisterRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||DeviceRegisterRespVO|DeviceRegisterRespVO|
|&emsp;&emsp;code|设备编码（唯一，供后续 API 鉴权使用）|string||
|&emsp;&emsp;mqttDeviceKey|百度 IoT MQTT 设备 Key（用于 MQTT 连接，未配置百度 IoT 时为空）|string||
|&emsp;&emsp;mqttDeviceSecret|百度 IoT MQTT 设备 Secret（用于 MQTT 连接，未配置百度 IoT 时为空）|string||
|&emsp;&emsp;licenseCredentialUrl|License 凭证文件下载地址（预签名 URL），硬件 GET 此地址即可下载 .license 文件；未激活时为空|string||
|&emsp;&emsp;licenseCredentialUrlExpiresIn|License 下载地址有效期（秒），过期后需通过激活接口重新获取|integer(int32)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"code": "MJ12345678",
		"mqttDeviceKey": "",
		"mqttDeviceSecret": "",
		"licenseCredentialUrl": "",
		"licenseCredentialUrlExpiresIn": 3600
	}
}
```


# 设备拍照 - 后端接收上传（临时）


## 硬件拍照上传（临时 permitAll）


**接口地址**:`/app-api/device/photo/upload`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>接收硬件图片，转存到 TOS。后续需加 Token 鉴权。</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photo_id|照片唯一标识（MQTT 下发）|query|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMapStringString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||object||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {}
}
```


# 小程序 - 设备照片


## 获取照片列表


**接口地址**:`/app-api/device/photo/list`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>分页查询用户的设备照片列表</p>



**请求示例**:


```javascript
{
  "pageNo": 1,
  "pageSize": 10,
  "deviceId": 1
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photoListReqVO|照片列表查询请求|body|true|PhotoListReqVO|PhotoListReqVO|
|&emsp;&emsp;pageNo|页码，从 1 开始||true|integer(int32)||
|&emsp;&emsp;pageSize|每页条数，最大值为 100||true|integer(int32)||
|&emsp;&emsp;deviceId|设备ID（可选，不传则查询用户所有设备的照片）||false|integer(int64)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultPageResultPhotoInfoRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||PageResultPhotoInfoRespVO|PageResultPhotoInfoRespVO|
|&emsp;&emsp;total|总量|integer(int64)||
|&emsp;&emsp;list|数据|array|PhotoInfoRespVO|
|&emsp;&emsp;&emsp;&emsp;id|照片ID|integer(int64)||
|&emsp;&emsp;&emsp;&emsp;photoId|照片唯一标识|string||
|&emsp;&emsp;&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;&emsp;&emsp;accessUrl|可访问的预签名URL（30分钟有效）|string||
|&emsp;&emsp;&emsp;&emsp;fileSize|文件大小（字节）|integer(int64)||
|&emsp;&emsp;&emsp;&emsp;contentType|文件类型|string||
|&emsp;&emsp;&emsp;&emsp;quality|拍摄质量|string||
|&emsp;&emsp;&emsp;&emsp;width|图片宽度（像素）|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;height|图片高度（像素）|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;capturedAt|拍摄时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;uploadedAt|上传完成时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;analysisId|关联的分析报告ID|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"total": 0,
		"list": [
			{
				"id": 123,
				"photoId": "1_1768276444560_abc123",
				"deviceId": 1,
				"accessUrl": "https://mojing-device-photo.tos-cn-guangzhou.volces.com/photos/1/xxx.jpg?X-Tos-Signature=...",
				"fileSize": 1048576,
				"contentType": "image/jpeg",
				"quality": "medium",
				"width": 1920,
				"height": 1080,
				"capturedAt": "",
				"uploadedAt": "",
				"analysisId": "analysis_123"
			}
		]
	}
}
```


## 获取照片访问地址


**接口地址**:`/app-api/device/photo/access`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>根据照片ID获取可访问的预签名URL</p>



**请求示例**:


```javascript
{
  "photoId": "1_1768276444560_abc123",
  "expirationMinutes": 30
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photoAccessReqVO|照片访问请求|body|true|PhotoAccessReqVO|PhotoAccessReqVO|
|&emsp;&emsp;photoId|照片唯一标识||true|string||
|&emsp;&emsp;expirationMinutes|预签名URL有效期（分钟），默认30分钟||false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultPhotoAccessRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||PhotoAccessRespVO|PhotoAccessRespVO|
|&emsp;&emsp;photoId|照片唯一标识|string||
|&emsp;&emsp;accessUrl|可访问的预签名URL|string||
|&emsp;&emsp;expiresAt|URL过期时间（Unix时间戳，毫秒）|integer(int64)||
|&emsp;&emsp;expirationMinutes|有效期（分钟）|integer(int32)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"photoId": "1_1768276444560_abc123",
		"accessUrl": "https://mojing-device-photo.tos-cn-guangzhou.volces.com/photos/1/xxx.jpg?X-Tos-Signature=...",
		"expiresAt": 1768278244560,
		"expirationMinutes": 30
	}
}
```


## 重定向到照片


**接口地址**:`/app-api/device/photo/redirect/{photoId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>直接重定向到照片的预签名URL（推荐方式，性能更好）</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photoId|照片唯一标识|path|true|string||
|expirationMinutes|预签名URL有效期（分钟），默认30分钟|query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 通过完整URL重定向到照片


**接口地址**:`/app-api/device/photo/redirect-by-url`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>直接传入完整的file URL，重定向到预签名URL（推荐方式）</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|fileUrl|完整的照片URL|query|true|string||
|expirationMinutes|预签名URL有效期（分钟），默认30分钟|query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 代理返回照片


**接口地址**:`/app-api/device/photo/proxy/{photoId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>直接返回图片字节流（备选方案，会增加服务器带宽压力）</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photoId|照片唯一标识|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 通过完整URL代理返回照片


**接口地址**:`/app-api/device/photo/proxy-by-url`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>直接传入完整的file URL，代理返回图片字节流</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|fileUrl|完整的照片URL|query|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 获取照片详情


**接口地址**:`/app-api/device/photo/info/{photoId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:<p>根据照片ID获取照片的详细信息</p>



**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|photoId|照片唯一标识|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultPhotoInfoRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||PhotoInfoRespVO|PhotoInfoRespVO|
|&emsp;&emsp;id|照片ID|integer(int64)||
|&emsp;&emsp;photoId|照片唯一标识|string||
|&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;accessUrl|可访问的预签名URL（30分钟有效）|string||
|&emsp;&emsp;fileSize|文件大小（字节）|integer(int64)||
|&emsp;&emsp;contentType|文件类型|string||
|&emsp;&emsp;quality|拍摄质量|string||
|&emsp;&emsp;width|图片宽度（像素）|integer(int32)||
|&emsp;&emsp;height|图片高度（像素）|integer(int32)||
|&emsp;&emsp;capturedAt|拍摄时间|string(date-time)||
|&emsp;&emsp;uploadedAt|上传完成时间|string(date-time)||
|&emsp;&emsp;analysisId|关联的分析报告ID|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"id": 123,
		"photoId": "1_1768276444560_abc123",
		"deviceId": 1,
		"accessUrl": "https://mojing-device-photo.tos-cn-guangzhou.volces.com/photos/1/xxx.jpg?X-Tos-Signature=...",
		"fileSize": 1048576,
		"contentType": "image/jpeg",
		"quality": "medium",
		"width": 1920,
		"height": 1080,
		"capturedAt": "",
		"uploadedAt": "",
		"analysisId": "analysis_123"
	}
}
```


# 硬件设备 - License 激活


## 激活设备 License


**接口地址**:`/app-api/device-license/activate`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:<p>需携带 X-Device-Code 和 Authorization: Bearer {token}。注册时已自动激活，此接口供补激活场景。</p>



**请求示例**:


```javascript
{
  "deviceCode": "MJ12345678",
  "hardwareFingerprint": "00:11:22:33:44:55"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|deviceLicenseActivateReqVO|硬件设备 - License 激活请求 VO|body|true|DeviceLicenseActivateReqVO|DeviceLicenseActivateReqVO|
|&emsp;&emsp;deviceCode|设备编码||true|string||
|&emsp;&emsp;hardwareFingerprint|硬件指纹（设备身份标识，如 MAC 地址等）||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultDeviceLicenseActivateRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||DeviceLicenseActivateRespVO|DeviceLicenseActivateRespVO|
|&emsp;&emsp;deviceCode|设备编码|string||
|&emsp;&emsp;activated|是否已激活|boolean||
|&emsp;&emsp;credentialPath|License 凭证文件路径（存储在对象存储中的路径）|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"deviceCode": "MJ12345678",
		"activated": true,
		"credentialPath": "https://example.com/license/license_1_1234567890.license"
	}
}
```


# 小程序 - 对话管理


## 上传语音


**接口地址**:`/app-api/chat/voice/upload`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|duration|语音时长（秒，可选）|query|false|integer(int32)||
|sessionId|会话ID（可选）|query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatVoiceUploadRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatVoiceUploadRespVO|ChatVoiceUploadRespVO|
|&emsp;&emsp;voiceUrl|语音URL|string||
|&emsp;&emsp;duration|语音时长（秒）|integer(int32)||
|&emsp;&emsp;voiceText|语音转文字|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"voiceUrl": "https://oss.example.com/chat/voices/xxx.mp3",
		"duration": 15,
		"voiceText": "你好，我想了解一下今天的运势"
	}
}
```


## 创建会话


**接口地址**:`/app-api/chat/session/create`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "type": 0,
  "title": "今日运势咨询"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|chatSessionCreateReqVO|小程序 - 创建会话 Request VO|body|true|ChatSessionCreateReqVO|ChatSessionCreateReqVO|
|&emsp;&emsp;deviceId|设备ID（可选，小程序会话为null）||false|integer(int64)||
|&emsp;&emsp;type|会话类型：0-小程序，1-硬件||false|integer(int32)||
|&emsp;&emsp;title|会话标题（可选）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatSessionCreateRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatSessionCreateRespVO|ChatSessionCreateRespVO|
|&emsp;&emsp;sessionId|会话ID|string||
|&emsp;&emsp;title|会话标题|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"sessionId": "session_123_1733046400000_a1b2c3",
		"title": "今日运势咨询"
	}
}
```


## 快捷问答


**接口地址**:`/app-api/chat/quick-question`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "sessionId": "session_123_1733046400000_a1b2c3",
  "questionId": "q001"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|quickQuestionReqVO|小程序 - 快捷问答 Request VO|body|true|QuickQuestionReqVO|QuickQuestionReqVO|
|&emsp;&emsp;sessionId|会话ID||true|string||
|&emsp;&emsp;questionId|问题ID||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultQuickQuestionRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||QuickQuestionRespVO|QuickQuestionRespVO|
|&emsp;&emsp;messageId|消息ID|string||
|&emsp;&emsp;content|问题内容|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"messageId": "msg_1733046400000_d4e5f6",
		"content": "今天运势如何？"
	}
}
```


## 发送消息（直连 Agent，流式返回）


**接口地址**:`/app-api/chat/message/send`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "sessionId": "session_123456",
  "messageType": "text",
  "content": "哈喽哈喽，魔镜～",
  "imageUrl": "https://oss.xxx/image.png",
  "voiceUrl": "https://oss.xxx/voice.mp3",
  "voiceDuration": 15,
  "analysisId": "analysis_20260104_abc123"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|chatAgentMessageSendReqVO|ChatAgentMessageSendReqVO|body|true|ChatAgentMessageSendReqVO|ChatAgentMessageSendReqVO|
|&emsp;&emsp;sessionId|会话 ID||true|string||
|&emsp;&emsp;messageType|消息类型：text/image/voice，目前先支持 text||true|string||
|&emsp;&emsp;content|文本内容（当 messageType = text 时必填）||false|string||
|&emsp;&emsp;imageUrl|图片 URL（当 messageType = image 时使用，可选）||false|string||
|&emsp;&emsp;voiceUrl|语音 URL（当 messageType = voice 时使用）||false|string||
|&emsp;&emsp;voiceDuration|语音时长（秒）||false|integer(int32)||
|&emsp;&emsp;analysisId|分析报告 ID（可选，用于关联当前对话的分析上下文）||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


## 上传图片


**接口地址**:`/app-api/chat/image/upload`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId|会话ID（可选）|query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatImageUploadRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatImageUploadRespVO|ChatImageUploadRespVO|
|&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;thumbnailUrl|缩略图URL|string||
|&emsp;&emsp;width|图片宽度|integer(int32)||
|&emsp;&emsp;height|图片高度|integer(int32)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"imageUrl": "https://oss.example.com/chat/images/xxx.jpg",
		"thumbnailUrl": "https://oss.example.com/chat/images/xxx_thumb.jpg",
		"width": 1920,
		"height": 1080
	}
}
```


## 获取对话日志列表


**接口地址**:`/app-api/chat/session/list`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|pageNo|页码|query|false|integer(int32)||
|pageSize|每页数量|query|false|integer(int32)||
|type|会话类型：0-小程序，1-硬件（可选）|query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatSessionListRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatSessionListRespVO|ChatSessionListRespVO|
|&emsp;&emsp;total|会话总数|integer(int64)||
|&emsp;&emsp;list|会话列表|array|ChatSessionVO|
|&emsp;&emsp;&emsp;&emsp;sessionId|会话ID|string||
|&emsp;&emsp;&emsp;&emsp;title|会话标题|string||
|&emsp;&emsp;&emsp;&emsp;type|会话类型：0-小程序，1-硬件|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;status|会话状态：0-进行中，1-已结束，2-已暂停|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;deviceId|设备ID|integer(int64)||
|&emsp;&emsp;&emsp;&emsp;deviceName|设备名称|string||
|&emsp;&emsp;&emsp;&emsp;lastMessage||LastMessageVO|LastMessageVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;content|消息内容|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;messageType|消息类型：text-文字，voice-语音，image-图片|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;sendTime|发送时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;updateTime|更新时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"total": 10,
		"list": [
			{
				"sessionId": "session_123_1733046400000_a1b2c3",
				"title": "今日运势咨询",
				"type": 0,
				"status": 0,
				"deviceId": 1,
				"deviceName": "魔镜设备001",
				"lastMessage": {
					"content": "今天运势不错",
					"messageType": "text",
					"sendTime": ""
				},
				"createTime": "",
				"updateTime": ""
			}
		]
	}
}
```


## 获取对话历史


**接口地址**:`/app-api/chat/history`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId|会话ID|query|true|string||
|pageNo|页码|query|false|integer(int32)||
|pageSize|每页数量|query|false|integer(int32)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultChatHistoryRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||ChatHistoryRespVO|ChatHistoryRespVO|
|&emsp;&emsp;total|消息总数|integer(int64)||
|&emsp;&emsp;list|消息列表|array|ChatMessageVO|
|&emsp;&emsp;&emsp;&emsp;messageId|消息ID|string||
|&emsp;&emsp;&emsp;&emsp;senderType|发送者类型：user-用户，ai-AI|string||
|&emsp;&emsp;&emsp;&emsp;messageType|消息类型：text-文字，voice-语音，image-图片|string||
|&emsp;&emsp;&emsp;&emsp;content|消息内容|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;thumbnailUrl|缩略图URL|string||
|&emsp;&emsp;&emsp;&emsp;voiceUrl|语音URL|string||
|&emsp;&emsp;&emsp;&emsp;voiceDuration|语音时长（秒）|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;voiceText|语音转文字|string||
|&emsp;&emsp;&emsp;&emsp;width|图片宽度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;height|图片高度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;sendTime|发送时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;isStructured|是否为结构化内容（仅AI消息可能为true）|boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"total": 50,
		"list": [
			{
				"messageId": "msg_1733046400000_d4e5f6",
				"senderType": "user",
				"messageType": "text",
				"content": "你好",
				"imageUrl": "https://oss.example.com/chat/images/xxx.jpg",
				"thumbnailUrl": "https://oss.example.com/chat/images/xxx_thumb.jpg",
				"voiceUrl": "https://oss.example.com/chat/voices/xxx.mp3",
				"voiceDuration": 15,
				"voiceText": "你好，我想了解一下今天的运势",
				"width": 1920,
				"height": 1080,
				"sendTime": "",
				"isStructured": true
			}
		]
	}
}
```


## 删除对话会话


**接口地址**:`/app-api/chat/session/delete`


**请求方式**:`DELETE`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId|会话ID|query|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


# 小程序 - 深度分析


## 切换穿搭风格


**接口地址**:`/app-api/analysis/outfit/switch`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "analysisId": "analysis_outfit_001",
  "currentStyleId": "style_001"
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|outfitSwitchReqVO|穿搭风格切换请求|body|true|OutfitSwitchReqVO|OutfitSwitchReqVO|
|&emsp;&emsp;analysisId|分析报告ID||true|string||
|&emsp;&emsp;currentStyleId|当前风格ID||true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultOutfitStyleVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||OutfitStyleVO|OutfitStyleVO|
|&emsp;&emsp;styleId|风格ID|string||
|&emsp;&emsp;styleName|风格名称|string||
|&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;description|描述|string||
|&emsp;&emsp;colorScheme|色系|array|string|
|&emsp;&emsp;suitableOccasions|适合场合|array|string|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"styleId": "style_001",
		"styleName": "温柔淑女风",
		"imageUrl": "",
		"description": "",
		"colorScheme": "[\"米白\",\"浅粉\",\"裸色\"]",
		"suitableOccasions": "[\"日常通勤\",\"约会\",\"聚会\"]"
	}
}
```


## 手动修正面容分析


**接口地址**:`/app-api/analysis/face/correction`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "analysisId": "",
  "corrections": [
    {
      "featureName": "眼睛",
      "correctedType": "桃花眼",
      "reason": "用户自定义"
    }
  ]
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|faceCorrectionReqVO|面容分析修正请求|body|true|FaceCorrectionReqVO|FaceCorrectionReqVO|
|&emsp;&emsp;analysisId|分析报告ID||true|string||
|&emsp;&emsp;corrections|修正列表||true|array|CorrectionVO|
|&emsp;&emsp;&emsp;&emsp;featureName|特征名称||true|string||
|&emsp;&emsp;&emsp;&emsp;correctedType|修正后的类型||true|string||
|&emsp;&emsp;&emsp;&emsp;reason|修正原因||false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultFaceCorrectionRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||FaceCorrectionRespVO|FaceCorrectionRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;correctedFeatures|修正后的特征列表|array|CorrectedFeatureVO|
|&emsp;&emsp;&emsp;&emsp;featureName|特征名称|string||
|&emsp;&emsp;&emsp;&emsp;originalType|原始类型|string||
|&emsp;&emsp;&emsp;&emsp;correctedType|修正后类型|string||
|&emsp;&emsp;&emsp;&emsp;updateTime|更新时间|string(date-time)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"correctedFeatures": [
			{
				"featureName": "眼睛",
				"originalType": "杏眼",
				"correctedType": "桃花眼",
				"updateTime": ""
			}
		]
	}
}
```


## 深度对比分析


**接口地址**:`/app-api/analysis/compare`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "analysisType": "skin",
  "analysisIds": []
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|compareAnalysisReqVO|对比分析请求|body|true|CompareAnalysisReqVO|CompareAnalysisReqVO|
|&emsp;&emsp;analysisType|分析类型||true|string||
|&emsp;&emsp;analysisIds|要对比的分析报告ID列表（2-5个）||true|array|string|
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultCompareAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||CompareAnalysisRespVO|CompareAnalysisRespVO|
|&emsp;&emsp;compareId|对比报告ID|string||
|&emsp;&emsp;analysisType|分析类型|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;description|对比描述/对比概况|string||
|&emsp;&emsp;summaryPoints|对比要点列表（来自 summary_points）|array|string|
|&emsp;&emsp;currentImageUrl|当前图片URL（最新的）|string||
|&emsp;&emsp;previousImageUrl|上一次图片URL（对比用）|string||
|&emsp;&emsp;compareItems|对比项列表|array|CompareItemVO|
|&emsp;&emsp;&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;&emsp;&emsp;date|日期|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;scores|评分|object||
|&emsp;&emsp;changes|变化列表|array|ChangeVO|
|&emsp;&emsp;&emsp;&emsp;metric|指标|string||
|&emsp;&emsp;&emsp;&emsp;change|变化值|string||
|&emsp;&emsp;&emsp;&emsp;trend|趋势|string||
|&emsp;&emsp;&emsp;&emsp;comment|评价|string||
|&emsp;&emsp;chartData||ChartDataVO|ChartDataVO|
|&emsp;&emsp;&emsp;&emsp;labels|标签列表|array|string|
|&emsp;&emsp;&emsp;&emsp;datasets|数据集|array|DatasetVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;label|标签|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;data|数据|array|integer|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"compareId": "",
		"analysisType": "",
		"createTime": "",
		"description": "",
		"summaryPoints": [],
		"currentImageUrl": "",
		"previousImageUrl": "",
		"compareItems": [
			{
				"analysisId": "",
				"date": "",
				"imageUrl": "",
				"scores": {}
			}
		],
		"changes": [
			{
				"metric": "保湿度",
				"change": "+10%",
				"trend": "up",
				"comment": ""
			}
		],
		"chartData": {
			"labels": [],
			"datasets": [
				{
					"label": "2025-11-01",
					"data": []
				}
			]
		}
	}
}
```


## 深度皮肤分析


**接口地址**:`/app-api/analysis/skin/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultSkinAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||SkinAnalysisRespVO|SkinAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;summary|分析摘要|string||
|&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;problemAreas|问题区域列表|array|ProblemAreaVO|
|&emsp;&emsp;&emsp;&emsp;areaName|区域名称|string||
|&emsp;&emsp;&emsp;&emsp;issue|问题描述|string||
|&emsp;&emsp;&emsp;&emsp;severity|严重程度|string||
|&emsp;&emsp;&emsp;&emsp;position||PositionVO|PositionVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;x|X坐标|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;y|Y坐标|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;width|宽度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;height|高度|integer(int32)||
|&emsp;&emsp;skinScores||SkinScoreVO|SkinScoreVO|
|&emsp;&emsp;&emsp;&emsp;moisture|保湿度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;oilControl|控油|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;smoothness|光滑度|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;elasticity|弹性|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;overall|综合评分|integer(int32)||
|&emsp;&emsp;suggestions|建议列表|array|string|
|&emsp;&emsp;quarterlyAnalysis||QuarterlyAnalysisVO|QuarterlyAnalysisVO|
|&emsp;&emsp;&emsp;&emsp;quarter|季度|string||
|&emsp;&emsp;&emsp;&emsp;trend|趋势|string||
|&emsp;&emsp;&emsp;&emsp;description|详细描述|string||
|&emsp;&emsp;&emsp;&emsp;chartData|图表数据|array|ChartDataVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;labels|标签列表|array|string|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;datasets|数据集|array|DatasetVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;label|标签|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;data|数据|array|integer|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"summary": "",
		"imageUrl": "",
		"problemAreas": [
			{
				"areaName": "T区",
				"issue": "轻微出油",
				"severity": "low",
				"position": {
					"x": 100,
					"y": 150,
					"width": 50,
					"height": 30
				}
			}
		],
		"skinScores": {
			"moisture": 75,
			"oilControl": 65,
			"smoothness": 80,
			"elasticity": 70,
			"overall": 72
		},
		"suggestions": [],
		"quarterlyAnalysis": {
			"quarter": "Q4",
			"trend": "干燥风险上升",
			"description": "",
			"chartData": [
				{
					"labels": [],
					"datasets": [
						{
							"label": "2025-11-01",
							"data": []
						}
					]
				}
			]
		}
	}
}
```


## 皮肤深度分析（整合三个报告）


**接口地址**:`/app-api/analysis/skin/deep/{baseAnalysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|baseAnalysisId|基础分析ID（格式：{userId}_{timestamp}_{random}）|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultSkinDeepAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||SkinDeepAnalysisRespVO|SkinDeepAnalysisRespVO|
|&emsp;&emsp;baseAnalysisId|基础分析ID（用于关联三个报告）|string||
|&emsp;&emsp;userImageUrl|用户照片URL|string||
|&emsp;&emsp;skinTags|皮肤问题标签列表|array|SkinTagVO|
|&emsp;&emsp;&emsp;&emsp;name|问题名称|string||
|&emsp;&emsp;&emsp;&emsp;severity|严重程度|string||
|&emsp;&emsp;&emsp;&emsp;iconType|图标类型|string||
|&emsp;&emsp;comparisonDescription|皮肤状态描述（变化对比，仅非首次上传时有值）|string||
|&emsp;&emsp;hasComparison|是否有对比数据（非首次上传）|boolean||
|&emsp;&emsp;skincareAdvice||SkincareAdviceVO|SkincareAdviceVO|
|&emsp;&emsp;&emsp;&emsp;mainAdvice|主要建议|string||
|&emsp;&emsp;&emsp;&emsp;additionalTip|附加提示|string||
|&emsp;&emsp;&emsp;&emsp;adviceList|建议列表|array|string|
|&emsp;&emsp;skinOverview||SkinOverviewVO|SkinOverviewVO|
|&emsp;&emsp;&emsp;&emsp;skinType|皮肤类型|string||
|&emsp;&emsp;&emsp;&emsp;advantages|皮肤优点|string||
|&emsp;&emsp;&emsp;&emsp;cautions|注意事项|string||
|&emsp;&emsp;basicStatusTags|基础状态标签列表|array|string|
|&emsp;&emsp;basicStatusDescription|基础状态描述|string||
|&emsp;&emsp;uniformityAnalysis|皮肤均匀程度分析|string||
|&emsp;&emsp;structureAnalysis|结构解析|string||
|&emsp;&emsp;localAnalysis|局部解析|string||
|&emsp;&emsp;rawReportData|原始报告数据（用于调试或扩展）|object||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"baseAnalysisId": "",
		"userImageUrl": "",
		"skinTags": [
			{
				"name": "重度出油",
				"severity": "warning/success/error",
				"iconType": "warning/success"
			}
		],
		"comparisonDescription": "",
		"hasComparison": true,
		"skincareAdvice": {
			"mainAdvice": "",
			"additionalTip": "",
			"adviceList": []
		},
		"skinOverview": {
			"skinType": "油性皮肤",
			"advantages": "",
			"cautions": ""
		},
		"basicStatusTags": [],
		"basicStatusDescription": "",
		"uniformityAnalysis": "",
		"structureAnalysis": "",
		"localAnalysis": "",
		"rawReportData": {}
	}
}
```


## 皮肤对比深度分析


**接口地址**:`/app-api/analysis/skin/compare/{baseAnalysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|baseAnalysisId|基础分析ID（格式：{userId}_{timestamp}_{random}）|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultCompareAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||CompareAnalysisRespVO|CompareAnalysisRespVO|
|&emsp;&emsp;compareId|对比报告ID|string||
|&emsp;&emsp;analysisType|分析类型|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;description|对比描述/对比概况|string||
|&emsp;&emsp;summaryPoints|对比要点列表（来自 summary_points）|array|string|
|&emsp;&emsp;currentImageUrl|当前图片URL（最新的）|string||
|&emsp;&emsp;previousImageUrl|上一次图片URL（对比用）|string||
|&emsp;&emsp;compareItems|对比项列表|array|CompareItemVO|
|&emsp;&emsp;&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;&emsp;&emsp;date|日期|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;scores|评分|object||
|&emsp;&emsp;changes|变化列表|array|ChangeVO|
|&emsp;&emsp;&emsp;&emsp;metric|指标|string||
|&emsp;&emsp;&emsp;&emsp;change|变化值|string||
|&emsp;&emsp;&emsp;&emsp;trend|趋势|string||
|&emsp;&emsp;&emsp;&emsp;comment|评价|string||
|&emsp;&emsp;chartData||ChartDataVO|ChartDataVO|
|&emsp;&emsp;&emsp;&emsp;labels|标签列表|array|string|
|&emsp;&emsp;&emsp;&emsp;datasets|数据集|array|DatasetVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;label|标签|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;data|数据|array|integer|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"compareId": "",
		"analysisType": "",
		"createTime": "",
		"description": "",
		"summaryPoints": [],
		"currentImageUrl": "",
		"previousImageUrl": "",
		"compareItems": [
			{
				"analysisId": "",
				"date": "",
				"imageUrl": "",
				"scores": {}
			}
		],
		"changes": [
			{
				"metric": "保湿度",
				"change": "+10%",
				"trend": "up",
				"comment": ""
			}
		],
		"chartData": {
			"labels": [],
			"datasets": [
				{
					"label": "2025-11-01",
					"data": []
				}
			]
		}
	}
}
```


## 获取深度分析报告


**接口地址**:`/app-api/analysis/report/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultAnalysisReportRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||AnalysisReportRespVO|AnalysisReportRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;analysisType|分析类型|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;reportData|报告数据（JSON对象）|object||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "analysis_skin_001",
		"analysisType": "skin",
		"createTime": "",
		"reportData": {}
	}
}
```


## 深度穿搭分析


**接口地址**:`/app-api/analysis/outfit/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultOutfitAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||OutfitAnalysisRespVO|OutfitAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;suggestions|建议摘要|string||
|&emsp;&emsp;styleTags|风格标签|array|string|
|&emsp;&emsp;recommendedStyles|推荐风格列表|array|OutfitStyleVO|
|&emsp;&emsp;&emsp;&emsp;styleId|风格ID|string||
|&emsp;&emsp;&emsp;&emsp;styleName|风格名称|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;description|描述|string||
|&emsp;&emsp;&emsp;&emsp;colorScheme|色系|array|string|
|&emsp;&emsp;&emsp;&emsp;suitableOccasions|适合场合|array|string|
|&emsp;&emsp;detailAnalysis||DetailAnalysisVO|DetailAnalysisVO|
|&emsp;&emsp;&emsp;&emsp;colorRecommendations|颜色推荐|string||
|&emsp;&emsp;&emsp;&emsp;styleRecommendations|风格推荐|string||
|&emsp;&emsp;&emsp;&emsp;accessoryTips|配饰建议|string||
|&emsp;&emsp;currentStyleIndex|当前风格索引|integer(int32)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"suggestions": "",
		"styleTags": [],
		"recommendedStyles": [
			{
				"styleId": "style_001",
				"styleName": "温柔淑女风",
				"imageUrl": "",
				"description": "",
				"colorScheme": "[\"米白\",\"浅粉\",\"裸色\"]",
				"suitableOccasions": "[\"日常通勤\",\"约会\",\"聚会\"]"
			}
		],
		"detailAnalysis": {
			"colorRecommendations": "",
			"styleRecommendations": "",
			"accessoryTips": ""
		},
		"currentStyleIndex": 0
	}
}
```


## 深度妆容分析


**接口地址**:`/app-api/analysis/makeup/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMakeupAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MakeupAnalysisRespVO|MakeupAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;analysisMarkers|分析标记列表|array|AnalysisMarkerVO|
|&emsp;&emsp;&emsp;&emsp;area|区域|string||
|&emsp;&emsp;&emsp;&emsp;description|描述|string||
|&emsp;&emsp;&emsp;&emsp;score|评分|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;position|位置坐标|object||
|&emsp;&emsp;praise||PraiseVO|PraiseVO|
|&emsp;&emsp;&emsp;&emsp;overallScore|综合评分|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;comment|评价内容|string||
|&emsp;&emsp;&emsp;&emsp;highlights|亮点列表|array|string|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"imageUrl": "",
		"analysisMarkers": [
			{
				"area": "眼妆",
				"description": "眼影晕染自然",
				"score": 88,
				"position": {}
			}
		],
		"praise": {
			"overallScore": 90,
			"comment": "",
			"highlights": []
		}
	}
}
```


## 深度妆容建议


**接口地址**:`/app-api/analysis/makeup/suggestion/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|isFirst|是否首次分析（默认false）|query|false|boolean||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMakeupSuggestionRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MakeupSuggestionRespVO|MakeupSuggestionRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;isFirst|是否首次分析|boolean||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;advantages|优势分析（首次）|string||
|&emsp;&emsp;recommendedStyle||RecommendedStyleVO|RecommendedStyleVO|
|&emsp;&emsp;&emsp;&emsp;styleName|风格名称|string||
|&emsp;&emsp;&emsp;&emsp;styleImage|风格图片|string||
|&emsp;&emsp;&emsp;&emsp;description|描述|string||
|&emsp;&emsp;&emsp;&emsp;suitableOccasions|适合场合|array|string|
|&emsp;&emsp;practicalTips|实用技巧（首次）|array|PracticalTipVO|
|&emsp;&emsp;&emsp;&emsp;step|步骤|string||
|&emsp;&emsp;&emsp;&emsp;tip|技巧|string||
|&emsp;&emsp;todayFocus|今日重点（非首次）|string||
|&emsp;&emsp;makeupDemo||MakeupDemoVO|MakeupDemoVO|
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL|string||
|&emsp;&emsp;&emsp;&emsp;styleName|风格名称|string||
|&emsp;&emsp;stepsDescription|步骤描述（非首次）|array|string|
|&emsp;&emsp;fullReportUrl|完整报告链接（非首次）|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"isFirst": true,
		"createTime": "",
		"advantages": "",
		"recommendedStyle": {
			"styleName": "温柔日常妆",
			"styleImage": "",
			"description": "",
			"suitableOccasions": []
		},
		"practicalTips": [
			{
				"step": "底妆",
				"tip": ""
			}
		],
		"todayFocus": "",
		"makeupDemo": {
			"imageUrl": "",
			"styleName": "清新甜美妆"
		},
		"stepsDescription": [],
		"fullReportUrl": ""
	}
}
```


## 妆容推荐分析


**接口地址**:`/app-api/analysis/makeup/recommend/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultMakeupRecommendRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||MakeupRecommendRespVO|MakeupRecommendRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;userImageUrl|用户图片URL|string||
|&emsp;&emsp;advantages|您的优势|string||
|&emsp;&emsp;primaryStyle||MakeupStyleVO|MakeupStyleVO|
|&emsp;&emsp;&emsp;&emsp;name|妆容名称|string||
|&emsp;&emsp;&emsp;&emsp;description|风格说明|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL（首选妆容使用用户图片）|string||
|&emsp;&emsp;otherStyles|其它推荐妆容风格|array|MakeupStyleVO|
|&emsp;&emsp;&emsp;&emsp;name|妆容名称|string||
|&emsp;&emsp;&emsp;&emsp;description|风格说明|string||
|&emsp;&emsp;&emsp;&emsp;imageUrl|图片URL（首选妆容使用用户图片）|string||
|&emsp;&emsp;practicalTips|实操要点|array|MakeupTipVO|
|&emsp;&emsp;&emsp;&emsp;title|标题|string||
|&emsp;&emsp;&emsp;&emsp;content|内容|string||
|&emsp;&emsp;analysisLogic|分析逻辑|array|AnalysisLogicVO|
|&emsp;&emsp;&emsp;&emsp;dimension|维度|string||
|&emsp;&emsp;&emsp;&emsp;analysis|分析内容|string||
|&emsp;&emsp;customMakeupTechnique|定制化妆手法|string||
|&emsp;&emsp;commonMakeupTechnique|常用化妆手法|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"userImageUrl": "",
		"advantages": "",
		"primaryStyle": {
			"name": "港风妆",
			"description": "",
			"imageUrl": ""
		},
		"otherStyles": [
			{
				"name": "港风妆",
				"description": "",
				"imageUrl": ""
			}
		],
		"practicalTips": [
			{
				"title": "无暇瓷感底妆",
				"content": ""
			}
		],
		"analysisLogic": [
			{
				"dimension": "脸型与妆容",
				"analysis": ""
			}
		],
		"customMakeupTechnique": "",
		"commonMakeupTechnique": ""
	}
}
```


## 获取会话中最新的分析报告ID


**接口地址**:`/app-api/analysis/latest-id`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|sessionId|会话ID|query|true|string||
|analysisType|分析类型（fortune/skin/face/health/makeup等）|query|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultString|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": ""
}
```


## 获取分析历史记录


**接口地址**:`/app-api/analysis/history`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisType|分析类型|query|true|string||
|pageNo|页码，从 1 开始|query|true|string||
|pageSize|每页条数，最大值为 100|query|true|string||
|startDate|开始日期|query|false|string||
|endDate|结束日期|query|false|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultPageResultAnalysisHistoryItemVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||PageResultAnalysisHistoryItemVO|PageResultAnalysisHistoryItemVO|
|&emsp;&emsp;total|总量|integer(int64)||
|&emsp;&emsp;list|数据|array|AnalysisHistoryItemVO|
|&emsp;&emsp;&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;&emsp;&emsp;analysisType|分析类型|string||
|&emsp;&emsp;&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;&emsp;&emsp;summary|摘要|string||
|&emsp;&emsp;&emsp;&emsp;thumbnailUrl|缩略图URL|string||
|&emsp;&emsp;&emsp;&emsp;overallScore|综合评分|integer(int32)||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"total": 0,
		"list": [
			{
				"analysisId": "",
				"analysisType": "",
				"createTime": "",
				"summary": "",
				"thumbnailUrl": "",
				"overallScore": 0
			}
		]
	}
}
```


## 深度中医健康分析


**接口地址**:`/app-api/analysis/health/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultHealthAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||HealthAnalysisRespVO|HealthAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;imageUrl|用户图片URL|string||
|&emsp;&emsp;overview|整体概况|string||
|&emsp;&emsp;skinOverview|皮肤概况|string||
|&emsp;&emsp;tcmAnalysis||TcmAnalysisVO|TcmAnalysisVO|
|&emsp;&emsp;&emsp;&emsp;tags|体质标签列表|array|string|
|&emsp;&emsp;&emsp;&emsp;faceDiagnosis|面诊定位列表|array|FaceDiagnosisVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;position|位置|string||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;coordinate||CoordinateVO|CoordinateVO|
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;x|X坐标|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;y|Y坐标|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;&emsp;&emsp;annotation|标注说明|string||
|&emsp;&emsp;symptomInference|症状推理列表|array|string|
|&emsp;&emsp;lifestyleHabits|生活习惯建议|array|LifestyleVO|
|&emsp;&emsp;&emsp;&emsp;title|标题|string||
|&emsp;&emsp;&emsp;&emsp;content|内容|string||
|&emsp;&emsp;dietPlan||DietPlanVO|DietPlanVO|
|&emsp;&emsp;&emsp;&emsp;stapleFood|主食建议|array|string|
|&emsp;&emsp;&emsp;&emsp;teaDrink|茶饮建议|string||
|&emsp;&emsp;&emsp;&emsp;taboo|忌口|string||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"imageUrl": "",
		"overview": "",
		"skinOverview": "",
		"tcmAnalysis": {
			"tags": "[\"脾胃湿热\",\"肺燥津亏\"]",
			"faceDiagnosis": [
				{
					"position": "额头",
					"coordinate": {
						"x": 0,
						"y": 0
					},
					"annotation": "少量闭口粉刺"
				}
			]
		},
		"symptomInference": [],
		"lifestyleHabits": [
			{
				"title": "晨起敲胆经",
				"content": "用空拳从大腿外侧敲至膝关节..."
			}
		],
		"dietPlan": {
			"stapleFood": [],
			"teaDrink": "",
			"taboo": ""
		}
	}
}
```


## 深度运势分析


**接口地址**:`/app-api/analysis/fortune`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|date|日期（YYYY-MM-DD），不传则为今日|query|false|string(date)||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultFortuneAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||FortuneAnalysisRespVO|FortuneAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;date|日期|string(date)||
|&emsp;&emsp;summary|分析摘要|string||
|&emsp;&emsp;fortuneScores|运势评分列表|array|FortuneScoreVO|
|&emsp;&emsp;&emsp;&emsp;category|类别|string||
|&emsp;&emsp;&emsp;&emsp;score|评分|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;level|等级|string||
|&emsp;&emsp;&emsp;&emsp;comment|评价|string||
|&emsp;&emsp;luckyGuide||LuckyGuideVO|LuckyGuideVO|
|&emsp;&emsp;&emsp;&emsp;luckyColor|幸运颜色|string||
|&emsp;&emsp;&emsp;&emsp;luckyNumber|幸运数字|integer(int32)||
|&emsp;&emsp;&emsp;&emsp;luckyDirection|幸运方位|string||
|&emsp;&emsp;&emsp;&emsp;luckyTime|幸运时间|string||
|&emsp;&emsp;dailyTips|每日建议|array|string|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "fortune_20251118",
		"date": "",
		"summary": "",
		"fortuneScores": [
			{
				"category": "综合运势",
				"score": 85,
				"level": "优",
				"comment": ""
			}
		],
		"luckyGuide": {
			"luckyColor": "蓝色",
			"luckyNumber": 7,
			"luckyDirection": "东北",
			"luckyTime": "10:00-12:00"
		},
		"dailyTips": []
	}
}
```


## 深度面容分析


**接口地址**:`/app-api/analysis/face/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultFaceAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||FaceAnalysisRespVO|FaceAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;userImageUrl|用户图片URL|string||
|&emsp;&emsp;overview|面容概况描述|string||
|&emsp;&emsp;overallStyle||OverallStyleVO|OverallStyleVO|
|&emsp;&emsp;&emsp;&emsp;term|专业术语|string||
|&emsp;&emsp;&emsp;&emsp;basis|判断依据|string||
|&emsp;&emsp;facialFeatures|五官特征列表|array|FacialFeatureVO|
|&emsp;&emsp;&emsp;&emsp;featureName|特征名称|string||
|&emsp;&emsp;&emsp;&emsp;term|专业术语|string||
|&emsp;&emsp;&emsp;&emsp;basis|判断依据|string||
|&emsp;&emsp;celebrityReference||CelebrityReferenceVO|CelebrityReferenceVO|
|&emsp;&emsp;&emsp;&emsp;name|明星姓名|string||
|&emsp;&emsp;&emsp;&emsp;type|明星类型|string||
|&emsp;&emsp;&emsp;&emsp;features|特征描述|string||
|&emsp;&emsp;&emsp;&emsp;imageUrls|明星图片URL列表|array|string|
|&emsp;&emsp;manualCorrectionAvailable|是否支持手动修正|boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"userImageUrl": "",
		"overview": "",
		"overallStyle": {
			"term": "淡颜系",
			"basis": ""
		},
		"facialFeatures": [
			{
				"featureName": "脸型",
				"term": "瓜子脸",
				"basis": ""
			}
		],
		"celebrityReference": {
			"name": "宋轶",
			"type": "优雅型",
			"features": "",
			"imageUrls": []
		},
		"manualCorrectionAvailable": true
	}
}
```


## 明星对比分析


**接口地址**:`/app-api/analysis/celebrity/{analysisId}`


**请求方式**:`GET`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|analysisId|分析报告ID|path|true|string||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultCelebrityAnalysisRespVO|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||CelebrityAnalysisRespVO|CelebrityAnalysisRespVO|
|&emsp;&emsp;analysisId|分析报告ID|string||
|&emsp;&emsp;createTime|创建时间|string(date-time)||
|&emsp;&emsp;celebrityName|明星姓名|string||
|&emsp;&emsp;celebrityType|明星类型|string||
|&emsp;&emsp;features|相似特点描述|string||
|&emsp;&emsp;imageUrls|明星对比图片URL列表|array|string|
|&emsp;&emsp;similarCelebrities|相似明星列表|array|string|
|&emsp;&emsp;summaryPoints|分析要点|array|string|
|&emsp;&emsp;followUpTopics|后续话题|array|string|


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": {
		"analysisId": "",
		"createTime": "",
		"celebrityName": "周依然",
		"celebrityType": "少年型",
		"features": "",
		"imageUrls": [],
		"similarCelebrities": [],
		"summaryPoints": [],
		"followUpTopics": []
	}
}
```


# Agent - 转发接口（临时）


## 转发第三方大模型请求到 Agent 后端（SSE流式）


**接口地址**:`/app-api/agent/forward/v1/chat/completions`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded`


**响应数据类型**:`*/*`


**接口描述**:


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK||


**响应参数**:


暂无


**响应示例**:
```javascript

```


# Agent - 设备指令下发


## Agent 统一硬件指令下发


**接口地址**:`/app-api/agent/device/command`


**请求方式**:`POST`


**请求数据类型**:`application/x-www-form-urlencoded,application/json`


**响应数据类型**:`*/*`


**接口描述**:


**请求示例**:


```javascript
{
  "deviceId": 1,
  "deviceCode": "MJ-00000001",
  "command": "volume_up",
  "params": {
    "step": 10
  }
}
```


**请求参数**:


| 参数名称 | 参数说明 | 请求类型    | 是否必须 | 数据类型 | schema |
| -------- | -------- | ----- | -------- | -------- | ------ |
|agentDeviceCommandReqVO|Agent - 设备指令下发请求|body|true|AgentDeviceCommandReqVO|AgentDeviceCommandReqVO|
|&emsp;&emsp;deviceId|设备数据库主键（与 deviceCode 至少传一个）||false|integer(int64)||
|&emsp;&emsp;deviceCode|设备编码（与 deviceId 至少传一个）||false|string||
|&emsp;&emsp;command|指令代码||true|string||
|&emsp;&emsp;params|指令参数，缺失时自动填充默认值||false|object||
|tenant-id|租户编号|header|false|integer(int32)||
|Authorization|认证 Token|header|false|string||


**响应状态**:


| 状态码 | 说明 | schema |
| -------- | -------- | ----- | 
|200|OK|CommonResultBoolean|


**响应参数**:


| 参数名称 | 参数说明 | 类型 | schema |
| -------- | -------- | ----- |----- | 
|code||integer(int32)|integer(int32)|
|msg||string||
|data||boolean||


**响应示例**:
```javascript
{
	"code": 0,
	"msg": "",
	"data": true
}
```


