# ============================================================
# provider（量潮智能体云服务端：注册中心 + 会话 API）—— 阿里云 FC 3.0 容器部署
# 数据落 OSS 桶（QTCLOUD_AGENT_STORE=oss，对象前缀 <tenant>/agents/、<tenant>/skills/、sessions/）；
# v0.1.2 起对外接口需要服务令牌或身份云 JWT；未配置 QTCLOUD_AGENT_TOKEN 时请求回 503。
# 凭证由 FC 角色注入（ALIBABA_CLOUD_*，含 STS token，见 store/oss.go 凭证链），
# 代码与配置不落任何密钥。
# ============================================================

# FC 默认角色：函数执行身份，凭证经环境变量注入
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtcloud-agent provider）"
}

# 数据桶最小读写：ListDir→ListObjects、ReadFile→GetObject、WriteFile→PutObject
resource "alicloud_ram_policy" "fc_oss" {
  policy_name = "${local.app_name_prefix}-fc-oss"
  description = "qtcloud-agent provider 数据桶最小读写权限"

  policy_document = jsonencode({
    Version = "1"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "oss:GetObject",
          "oss:PutObject",
          "oss:ListObjects"
        ]
        Resource = [
          "acs:oss:*:*:${alicloud_oss_bucket.secrets.bucket}",
          "acs:oss:*:*:${alicloud_oss_bucket.secrets.bucket}/*"
        ]
      }
    ]
  })
}

resource "alicloud_ram_role_policy_attachment" "fc_oss" {
  policy_name = alicloud_ram_policy.fc_oss.policy_name
  policy_type = "Custom"
  role_name   = alicloud_ram_role.fc.role_name
}

resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtcloud-agent 数据面（注册中心 + 会话 API）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  environment_variables = {
    QTCLOUD_AGENT_STORE               = "oss"
    ALIYUN_OSS_BUCKET                 = alicloud_oss_bucket.secrets.bucket
    ALIYUN_OSS_ENDPOINT               = local.oss_endpoint
    QTCLOUD_AGENT_AUTH_PUBLIC_KEY_PEM = var.auth_public_key_pem
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
