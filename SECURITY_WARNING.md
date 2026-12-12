# 安全警示 / Security Warning

**EvilMaid 只允许用于合法授权的安全审计。严禁用于任何非法网络攻击。**

**EvilMaid is intended solely for lawful, authorized security auditing. It must never be used for illegal cyber attacks.**

---

## 中文

### 允许的用途

- 对**你拥有所有权**的系统、网络与设备进行安全测试与加固验证。
- 在**持有书面授权**（授权书、测试委托合同、内部审批单等）的前提下，对客户或所属组织指定的目标开展渗透测试、红队评估与安全审计。
- 在隔离的实验、靶场或 CTF 环境中进行学习、教学与研究。

### 严禁的用途

- 未取得目标所有者明确授权，扫描、探测、入侵、控制或破坏任何系统、服务、账号与数据。
- 对关键信息基础设施、公共服务平台或任何第三方系统发起攻击、拒绝服务或数据窃取。
- 传播、售卖、租借本工具用于上述行为，或将本工具包装为攻击服务。
- 任何违反所在地法律法规的行为，包括但不限于《中华人民共和国网络安全法》《中华人民共和国刑法》第 285 条与第 286 条、以及目标所在司法辖区的同类法律。

### 内置高风险能力

本仓库包含双用途的安全测试能力，包括但不限于：命令执行、WebShell 管理、C2 通道、反向 Shell、凭证与哈希处理、漏洞利用载荷、批量扫描与攻击链编排。**这些能力一旦被滥用即可造成实质损害。** 部署与使用前请务必：

1. 阅读并落实 [安全模型](docs/zh-CN/security-model.md) 与 [安全加固指南](docs/zh-CN/security-hardening.md)。
2. 只在隔离环境或明确授权范围内启用 WebShell、C2、命令执行等能力。
3. 保持审批与审计日志开启，做到每一步操作可追溯。
4. 妥善保管 `config.yaml`、凭证、密钥与运行数据，避免将其提交到版本库。

### 责任

本项目的作者与贡献者不为任何未授权使用、滥用或由此产生的直接与间接损害承担责任。使用本工具即表示你已理解并接受：**全部合规责任与法律后果由使用者自行承担。**

---

## English

### Permitted use

- Security testing and hardening verification of systems, networks and devices **you own**.
- Penetration testing, red-team assessment and security audits of targets explicitly designated by a client or your own organization, **under written authorization** (engagement letter, statement of work, internal approval).

- Learning, teaching and research in isolated labs, ranges or CTF environments.

### Prohibited use

- Scanning, probing, exploiting, controlling or damaging any system, service, account or data without the target owner's explicit authorization.
- Attacks, denial of service or data theft against critical infrastructure, public service platforms or any third-party system.
- Distributing, selling or renting this tool for such activities, or repackaging it as an attack-for-hire service.
- Anything that violates applicable law, including but not limited to unauthorized access and interference statutes in the jurisdiction where you or the target resides.

### Bundled high-risk capabilities

This repository ships dual-use security testing capabilities, including but not limited to command execution, WebShell management, C2 channels, reverse shells, credential and hash handling, exploit payloads, bulk scanning and attack-chain orchestration. **Misuse can cause real damage.** Before deploying or using it:

1. Read and apply the [security model](docs/en-US/security-model.md) and the [hardening guide](docs/en-US/security-hardening.md).
2. Enable WebShell, C2 and command execution only in isolated environments or inside an explicitly authorized scope.
3. Keep approval gates and audit logs enabled so every action stays attributable.
4. Protect `config.yaml`, credentials, keys and runtime data, and never commit them to version control.

### Liability

The authors and contributors of this project accept no liability for unauthorized use, misuse, or any direct or indirect damage arising from it. By using this tool you accept that **all compliance obligations and legal consequences rest with you, the user.**

---

改编再发布版本：本工具是 [README](README.md)「归属与改动说明」所述上游项目的改编版，许可证与归属声明见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。
