package response

// Code 表示接口响应中的业务状态码。
//
// 约定：
//   - HTTP Status 负责表达协议层成功/失败，例如 200/400/500
//   - Code 负责表达业务层语义，便于前后端统一判断
type Code int

const (
	// CodeSuccess 表示请求成功。
	CodeSuccess Code = 0

	// CodeBadRequest 表示请求参数错误。
	CodeBadRequest Code = 40000

	// CodePasswordInvalid 表示密码不符合策略。
	CodePasswordInvalid Code = 40003

	// CodeUnauthorized 表示未登录或认证失败。
	CodeUnauthorized Code = 40100

	// CodeForbidden 表示无权限访问。
	CodeForbidden Code = 40300

	// CodeNotFound 表示请求的资源不存在。
	CodeNotFound Code = 40400

	// CodeConflict 表示资源冲突。
	CodeConflict Code = 40900

	// CodeInternalError 表示服务端内部错误。
	CodeInternalError Code = 50000

	// CodeTimeout 表示请求处理超时。
	CodeTimeout Code = 50400

	// CodeServiceUnavailable 表示依赖未启用或暂时不可用。
	CodeServiceUnavailable Code = 50300
)
