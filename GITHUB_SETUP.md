# GitHub 仓库设置指南

## 方法一：使用 GitHub CLI（推荐）

如果您已安装 GitHub CLI，可以运行：

```bash
# 创建并推送仓库
gh repo create monitor-system --public --source=. --remote=origin --push

# 或者设置为私有仓库
gh repo create monitor-system --private --source=. --remote=origin --push
```

## 方法二：手动创建仓库（如果没有 GitHub CLI）

### 步骤 1：在 GitHub 上创建仓库

1. 访问 https://github.com/new
2. 输入仓库名称（例如：`monitor-system`）
3. 选择公开（Public）或私有（Private）
4. **不要**勾选 "Initialize this repository with a README"
5. 点击 "Create repository"

### 步骤 2：添加远程仓库并推送

```bash
# 添加远程仓库（将 YOUR_USERNAME 替换为你的 GitHub 用户名）
git remote add origin https://github.com/YOUR_USERNAME/monitor-system.git

# 或者使用 SSH（如果你配置了 SSH 密钥）
git remote add origin git@github.com:YOUR_USERNAME/monitor-system.git

# 推送代码到 GitHub
git branch -M main
git push -u origin main
```

### 步骤 3：如果遇到认证问题

如果使用 HTTPS 需要输入用户名和密码：
- 用户名：你的 GitHub 用户名
- 密码：使用 Personal Access Token（不是密码）

创建 Personal Access Token：
1. 访问 https://github.com/settings/tokens
2. 点击 "Generate new token" -> "Generate new token (classic)"
3. 选择权限：至少需要 `repo` 权限
4. 生成后复制 token，用作密码

## 方法三：使用 GitHub API（需要 Personal Access Token）

```bash
# 设置环境变量
export GITHUB_TOKEN=your_personal_access_token
export GITHUB_USERNAME=your_username
export REPO_NAME=monitor-system

# 创建仓库
curl -X POST \
  -H "Authorization: token $GITHUB_TOKEN" \
  -H "Accept: application/vnd.github.v3+json" \
  https://api.github.com/user/repos \
  -d "{\"name\":\"$REPO_NAME\",\"description\":\"监控系统 - Vue + Go + VictoriaMetrics\",\"private\":false}"

# 添加远程仓库
git remote add origin https://github.com/$GITHUB_USERNAME/$REPO_NAME.git

# 推送代码
git branch -M main
git push -u origin main
```

## 验证

推送成功后，访问：
```
https://github.com/YOUR_USERNAME/monitor-system
```

你应该能看到所有代码文件。

