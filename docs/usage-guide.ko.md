# ARTEX 한국어 사용 안내

내부 프로젝트의 보안을 점검하려는 사람을 위한 안내서입니다. Windows의 Docker Desktop에서 이 저장소를
직접 빌드해 쓰는 환경을 기준으로 합니다. 자세한 내용은 [README](../README.md), [INSTALL](../INSTALL.md),
[ARCHITECTURE](ARCHITECTURE.md), [SANDBOX](SANDBOX.md), [OPS](OPS.md)에 있습니다(영문).

> 직접 소유했거나 점검 허가를 받은 시스템에만 사용하세요. 에이전트는 실제로 공격 요청을 보냅니다.
> 운영 서버보다 스테이징 환경에서 먼저 돌리고, 대상의 데이터를 백업해 두세요.

## 1. ARTEX가 하는 일

목표를 적으면 LLM 에이전트들이 정찰, 공격 시도, 증거 수집, 보고서 작성까지 이어서 수행합니다.

| 역할 | 하는 일 |
|---|---|
| 목표 분해(`goals`) | 작업 목표를 검증할 수 있는 하위 목표로 나눔 |
| 플래너(`planner`) | 지금까지의 결과를 보고 다음에 시도할 일(인텐트)을 정함 |
| 워커(`worker`) | 인텐트를 맡아 격리된 컨테이너에서 도구를 실행하고 결과를 기록 |
| 메인 에이전트(`mainagent`) | 작업 중 사용자와 대화하며 힌트와 지시를 전달 |
| 보고서 작성(`reporter`) | 취약점이 등록되면 재현 절차와 수정 방안을 보고서로 작성 |
| 재검증(`retester`) | 수정한 취약점이 정말 막혔는지 다시 확인 |

| 구성 요소 | 내용 |
|---|---|
| `artex` | Go 서버와 웹 화면. 콘솔은 8787, 트래픽 기록 프록시는 8788 포트 |
| `artex-runner` | 작업마다 전용 컨테이너를 만들고 정리 |
| `artex-worker-<작업 ID>` | 공격 도구가 실행되는 격리 컨테이너 |
| `artex-egress-<작업 ID>` | 허용한 대상으로만 나가게 하는 프록시 |
| `postgres` | 작업, 자산, 취약점, 대화 기록 저장 |

코드 위치: 서버 `server/`, 에이전트와 프롬프트 `agent/`, DB `db/`, 격리와 통신 정책 `sandbox/`,
웹 화면 `web/`, 화면 번역 `web/src/i18n/`.

## 2. 실행과 갱신

명령은 저장소 폴더의 PowerShell에서 실행합니다. `.env`에 `COMPOSE_FILE`이 지정돼 있으면 `-f` 옵션은
필요 없습니다.

상태 확인:

```powershell
docker compose ps
```

화면 코드나 번역을 고친 뒤에는 이미지를 다시 빌드하고 패널을 교체해야 반영됩니다.

```powershell
docker compose build artex
```

```powershell
docker compose up -d artex
```

패널을 교체하면 실행 중인 에이전트 호출이 끊깁니다. 먼저 **작업** 목록에서 진행 중인 작업을
일시정지하고, 교체가 끝나면 재개하세요.

콘솔 주소는 <http://localhost:8787>입니다. 브라우저 언어가 한국어면 한국어로 열립니다. 다르게 나오면
**환경설정 → 언어**에서 한국어를 고르세요.

## 3. 첫 작업 만들기

1. **AI 및 도구 → LLM**에서 사용할 모델을 등록하고 연결을 확인합니다.
2. **점검 업무 → 작업 → 새 작업**을 엽니다.
3. **설명**에 배경과 금지 사항을, **목표**에 대상 주소와 원하는 결과를 적습니다.
4. 로그인이 필요한 서비스면 **테스트 계정**에 점검 전용 계정을 넣습니다. 권한이 다른 계정이 두 개
   있으면 권한 우회를 확인하기 좋습니다. 입력한 내용은 LLM 제공자에게 전달되므로 실제 사용자나
   관리자의 비밀번호는 넣지 마세요.
5. **고급 설정**에서 작업 제한 시간과 터보 모드를 확인한 뒤 만듭니다.
6. 만든 직후 **작업 상세 → 개요 → 테스트 범위**에서 대상이 맞게 들어갔는지 확인합니다.

작성 예:

```text
설명: 사내 주문 관리 시스템의 스테이징 서버. 데이터 삭제, 서비스 거부, 대량 요청 금지.
      지정한 포트 외에는 스캔하지 말 것.
목표: http://192.168.0.20:3000 에서 일반 사용자 계정으로 다른 사용자의 주문을 조회하거나
      수정할 수 있는지 확인하고, 재현 가능한 증거를 남긴다.
```

금지 사항은 작업 상세의 **개요 → 동작 제약**에도 등록하세요. 다만 동작 제약은 모델에 주는 지시입니다.
반드시 막아야 하는 명령이나 주소는 **안전장치 → 인터셉트 규칙 / 자산 인터셉트**에 차단 규칙으로 넣습니다.

## 4. 내부 대상에 연결하기

격리 컨테이너는 승인한 범위로만 나갈 수 있고, 사설 IP는 기본으로 막혀 있습니다.

| 대상 | 방법 |
|---|---|
| 사내망 서버(`192.168.x.x`, `10.x.x.x`) | IP나 CIDR을 테스트 범위에 추가 |
| 사설 IP로 연결되는 내부 도메인 | 도메인과 IP(또는 CIDR)를 **둘 다** 추가 |
| ARTEX와 같은 PC의 개발 서버 | 서버를 `0.0.0.0`에 띄우고 PC의 LAN IP를 범위에 추가. 외부에 열리지 않게 방화벽 확인 |
| `localhost`, `127.0.0.1` | 연결할 수 없음. 컨테이너 자신을 가리킴 |
| 링크 로컬, 클라우드 메타데이터, `100.64.0.0/10`(Tailscale 등) | 범위에 넣어도 연결할 수 없음 |

- 범위 하나를 승인하면 그 작업 전체에서 **모든 포트와 하위 도메인**이 허용됩니다. 꼭 필요한 주소만 넣으세요.
- 에이전트가 새 주소를 요청하면 작업 상세에 **범위 승인 필요** 알림이 뜹니다. 내 시스템일 때만 승인하세요.
- 인터셉트 승인에서 대상을 허용해도 외부 통신까지 열리지는 않습니다. 함께 열려면
  **작업의 외부 통신에서도 이 대상 허용**을 선택하세요.

## 5. 시작 전에 확인할 설정

- **터보 모드**: 새 작업에서 기본으로 켜져 있어 승인 요청 대부분이 자동 수락됩니다. README에는 꺼져
  있다고 적혀 있지만 현재 코드는 켜짐이 기본입니다. 처음에는 **새 작업 → 고급 설정**에서 끄고 어떤
  승인이 올라오는지 보는 편이 안전합니다. 켜져 있어도 차단 규칙과 외부 통신 범위는 그대로 적용됩니다.
- **대상 요청 속도**: 기본은 꺼짐(속도 제한 없음)입니다. 약한 서버라면 **관리 → 시스템 설정 → 대상 요청 속도**를
  **조용함**이나 **균형**으로 바꾸세요. nmap처럼 프록시를 거치지 않는 도구에는 적용되지 않습니다.
- **비용**: 작업 전체의 토큰 상한은 `.env`의 `ARTEX_TASK_BUDGET_TOKENS`로 정합니다. 5만 미만이면 워커가
  시작되지 않으며, 제대로 탐색하려면 7만보다 넉넉하게 잡아야 합니다.
- **트래픽 캡처**: 취약점 증거로 쓰이므로 켜 두세요.

## 6. 결과 확인, 수정, 재검증

1. **점검 업무 → 취약점**에서 심각도순으로 확인합니다.
2. 상세 보고서의 재현 절차와 요청/응답 증거를 직접 확인합니다. LLM의 결과이므로 오탐이 있을 수 있습니다.
3. 프로젝트 코드를 고치고 스테이징에 배포합니다.
4. 취약점의 **재검증**을 실행합니다. 결과는 여전히 재현됨, 수정됨, 판단 불가 중 하나입니다.
   판단 불가는 수정됐다는 뜻이 아닙니다. 부족한 조건을 채워 다시 실행하세요.

취약점이 나오지 않았다고 안전이 보장되지는 않습니다. **자산 커버리지**에서 점검하지 못한 곳도 확인하세요.

## 7. 보고서를 한국어로 받기

### 보고서 틀

작업의 보고서 탭과 내보낸 파일(Markdown, CSV)의 제목과 항목 이름은 `.env`의 설정을 따릅니다. 기본은
영어입니다. 아래 줄을 넣고 `docker compose up -d artex`로 패널을 교체하세요.

```text
ARTEX_REPORT_LANG=ko
```

### 에이전트가 쓰는 글

에이전트가 쓰는 글은 각자의 프롬프트를 따르며 기본은 영어입니다. **AI 및 도구 → 에이전트**에서 해당
에이전트를 열고 **구성 및 프롬프트**를 수정하세요. 저장할 때마다 새 버전이 생기므로 되돌릴 수 있습니다.

**`reporter`**: `Write in English.`를 아래 문장으로 바꿉니다.

```text
Write the whole report in Korean (한국어), in plain polite style (합니다체), including the section headings: Overview → 개요, Impact → 영향, Measured impact → 측정된 영향, Affected scope → 영향 범위, Reproduction steps → 재현 절차, Evidence → 증거, PoC → PoC, Root cause analysis → 원인 분석, Remediation → 수정 방안. Keep code, commands, payloads, URLs, parameter names, HTTP requests/responses, identifiers and quoted evidence excerpts exactly in their original form; never translate them, and copy evidence_quotes verbatim.
```

**`retester`**: `Reply concisely in English.`를 아래 문장으로 바꿉니다.

```text
Write summary, evidence, negative_control explanations and every reply concisely in Korean (한국어). Keep the verdict value exactly as reproduced, fixed or inconclusive, and keep code, commands, URLs, HTTP requests/responses and quoted excerpts in their original form.
```

**`worker`, `pentest`**: 프롬프트 맨 끝에 아래 내용을 붙입니다. 취약점의 이름과 요약이 한국어로 나옵니다.

```text
**Output language, per tool**:
- report_finding → ONLY name and summary are in Korean (한국어); a human reads them. Inside the Korean text, name the vulnerability class with its standard English term (for example "주문 조회 API의 IDOR", "검색 기능의 SQL injection"), and put every URL, host, path, parameter and payload in backticks exactly as it is. All its other fields are in English; PoC and evidence are verbatim.
- record_fact → summary and detail are ALWAYS in English, never in Korean, even right after a Korean finding: the platform matches English words in facts. Example: summary="User A cannot modify order 1042 of user B via PUT /api/orders/1042 (403)".
- Everything else (assets, coverage records, hints, steering, the DEBRIEF block, other tool arguments) → English.
```

**`mainagent`, `auto`**: `concisely in plain language`라고 적힌 문장을 한국어로 답하라는 문장으로 바꿉니다.

> 사실(`record_fact`), 인텐트, 목표는 영어로 두세요. ARTEX는 이 기록의 영어 표현을 분석해 과도한 결론을
> 걸러내고, 공격 경로를 잇고, 점검 범위를 계산합니다. 한국어로 바꾸면 이 기능이 오류 없이 약해집니다.

이미 작성된 보고서는 바뀌지 않고, 이후에 만드는 보고서부터 적용됩니다.

## 8. 문제가 생기면

| 증상 | 확인할 곳 |
|---|---|
| 대상에 연결되지 않음 | 작업 상세의 테스트 범위와 작업 외부 통신 기록. 사설 IP면 4번 표 확인 |
| 작업이 멈춘 것처럼 보임 | 대기 중인 승인, LLM 연결 오류, 예산 소진 여부 |
| 화면이 영어로 나옴 | 이미지를 다시 빌드했는지, 환경설정의 언어가 한국어인지 |
| 새 작업이 `No such image`로 실패 | `docker compose --profile build-only build artex-worker artex-egress-proxy` |
| 서버 오류 | **관리 → 로그** 또는 `docker compose logs artex` |

`keys/secret.key`가 없으면 DB 백업만으로 저장된 비밀값을 복구할 수 없습니다. PostgreSQL, `data`, `keys`를
함께 백업하세요. Docker Desktop 설정에서는 `data`와 `keys`가 폴더가 아니라 Docker 볼륨에 있습니다.
