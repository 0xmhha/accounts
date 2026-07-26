# E — 코드 지식화 + MCP 서버 계획 (Phase 0–5)

- 작성일: 2026-07-26
- 근거 설계: `docs/adr/ADR-0005-knowledge-and-mcp-server.md`
- 범위: accounts SDK 지식화 + AI 에이전트용 MCP 서버
- 상태: 설계/계획(착수 전). 사용자 승인 후 Phase 1부터 구현.

> 원칙: (1) 정적 지식의 단일 소스는 accounts repo(스펙·벡터). (2) 실행형 tool은 실제 SDK로 뒷받침 — 답을 환각하지 않고 검증. (3) SDK 의존성 경량 유지 — MCP는 별도 저장소.

---

## 목표와 비목표

**목표**
- go-stablenet에서 코드를 짜는 AI 에이전트가 accounts SDK를 정확·효율적으로 쓰게 함.
- 비표준 지점(`0x16` 이중서명, `Extra` 비트필드, 네이티브-가스, no-Cancun `0x03` 거부)을 권위 있게 노출.
- 정적 지식(스펙·ADR·벡터·capability) + 실행형 검증 도구를 MCP로 제공.

**비목표(1차)**
- 범용 블록체인 지식 베이스(다른 체인) — go-stablenet + accounts SDK에 한정.
- 자동 코드 생성 에이전트 자체 — 서버는 지식·검증 제공, 코드 작성은 소비 측 에이전트.
- 관리자용 온체인 쓰기(거버넌스 multisig 등) — 범위 밖(기존 결정 유지).

---

## Phase 개요

| Phase | 작업 | 선행 | 산출물 |
|-------|------|------|--------|
| 0. 설계 | ADR-0005 + 본 계획 | — | 문서(완료) |
| 1. 코퍼스 | 지식 코퍼스 정비(API 레퍼런스·레시피·gotcha) | 0 | accounts repo `docs/` 보강 |
| 2. 스캐폴드 | `accounts-mcp` Go 스캐폴드 + resources + `search_knowledge` | 1, ADR-0006 | 서버 v0(읽기 전용) |
| 3. 실행형 tool | SDK 백엔드 tool(`derive_address`/`encode_decode`/`validate_encoding`/`get_tx_recipe`) | 2 | 서버 v0.1 |
| 4. 검색·호스팅 | 임베딩 시맨틱 검색 + HTTP/SSE(선택) | 3 | 서버 v0.2 |
| 5. 평가 | 에이전트가 서버로 샘플 태스크 구현 → 정확성/효율 측정 | 3 | eval 리포트 |

---

## Phase 1 — 지식 코퍼스 정비

**목표:** 기존 자산을 MCP-소비 가능하게 조직하고 빈 곳을 채운다. accounts repo `docs/`에 남긴다(단일 소스).

**단계**
1. **API 레퍼런스** — Go 패키지별·TS 모듈별 공개 표면을 distilled 레퍼런스로. 대상: `account`, `signing`, `tx`, `keystore`, `hdwallet`, `vault`, `token`, `transport`, `wallet`, `abi`, `ecies` / TS 대응 모듈. 소스는 doc 주석 + 시그니처.
2. **태스크 레시피(cookbook)** — 태스크→SDK 호출 매핑을 Go·TS 양쪽으로:
   - 계정 생성/키스토어 암복호화, HD 파생
   - 코인 전송(0x02), 컨트랙트 배포(CREATE/CREATE2), 호출
   - **fee-delegated tx(0x16)** — 이중서명 순서 포함
   - permit(EIP-2612)/transferWithAuthorization(EIP-3009), EIP-712/191 서명
   - ECIES 암복호화
3. **Gotcha 문서** — StableNet 특유 함정 통합: `0x16` 서명 순서, no-Cancun→`0x03` 거부, 가스는 네이티브 잔액에서(수수료-토큰 필드 없음), `Extra` authorized-tip, chainId 8282/8283.
4. **capability 매트릭스 정형화** — `cmd/e2e` 결과를 지원/미지원(예: `0x03` blob) 상태로 구조화(JSON) → resource로 노출 가능.

**수용 기준:** 각 tx type·주요 태스크가 Go·TS 코드 스니펫과 함께 1:1로 문서화. gotcha가 스펙 근거(파일:섹션)를 링크. 레퍼런스가 실제 시그니처와 일치.

---

## Phase 2 — `accounts-mcp` 스캐폴드 + resources

**목표:** 읽기 전용 MCP 서버로 정적 지식을 노출.

**단계**
1. 저장소 `0xmhha/accounts-mcp`(Go) 생성. `github.com/0xmhha/accounts`를 의존.
2. MCP Go SDK 선택 확정(ADR-0006) 후 stdio 서버 스캐폴드.
3. **resources** 등록(URI 스킴):
   - `spec://protocol/v0/{account,signing,transactions,params,system-contracts,rpc}`
   - `adr://{0001..0005}`
   - `vectors://core` (골든 벡터 정본)
   - `capability://matrix`
   - `api://go/{pkg}`, `api://ts/{module}`
   - `recipe://{task}`, `gotcha://{topic}`
4. 지식 소스 전략: 벡터/스펙은 accounts 모듈에서 `go:embed`로 읽어 **SDK 버전과 동기**. 문서 코퍼스는 빌드 시 vendoring 또는 모듈 embed.
5. **tool `search_knowledge(query)`** — 코퍼스 키워드/섹션 색인 검색, 관련 청크 + 소스 URI 반환.

**수용 기준:** MCP 클라이언트가 모든 resource를 열람하고 `search_knowledge`로 스펙/레시피를 찾을 수 있음. 벡터 resource가 accounts repo 정본과 바이트 동일.

---

## Phase 3 — 실행형 tool (SDK 백엔드)

**목표:** 답을 실제 SDK로 실행해 ground truth 제공.

**단계 — tool 목록**
1. `derive_address(keyHex)` — 개인키/공개키 → 주소(SDK `crypto`/`account`).
2. `encode_decode(kind, payload)` — `Extra` 비트필드 디코드, CREATE2 주소(EIP-1014), EIP-191/712 다이제스트, RLP 등(SDK).
3. `validate_encoding(txType, fields)` — SDK로 tx 조립 → raw + sighash 반환, 옵션으로 골든 벡터 대조.
4. `get_tx_recipe(txType, lang)` — Phase 1 레시피에서 해당 tx의 최소·정확한 스니펫(Go/TS) 반환.
5. `explain_field(topic)` — 프로토콜 개념 구조화 설명(스펙 근거 링크).
6. `list_capabilities()` — capability 매트릭스(미지원 항목 명시).

**수용 기준:** 각 실행형 tool의 출력이 해당 conformance 벡터/`cmd/e2e` 결과와 일치. 에이전트가 `validate_encoding`으로 자신의 이해를 검증 가능.

---

## Phase 4 — 검색·호스팅 (선택)

- 임베딩 기반 시맨틱 검색(코퍼스 청크 임베딩) — 키워드로 놓치는 개념 질의 보완.
- HTTP/SSE 전송 추가 — 팀 공유용 호스팅(로컬 stdio와 병행).
- 채택은 Phase 3 사용성 평가 후 결정.

---

## Phase 5 — 평가

- 에이전트에게 샘플 태스크(예: fee-delegated 전송 구현, CREATE2 배포+호출) 부여 → 서버만으로 구현.
- 측정: 정확성(벡터/노드 대조 통과), 효율(재질문·오류 감소), 커버리지(어떤 질의가 미해결).
- 결과로 코퍼스/도구 갭을 다음 라운드 작업으로 환류.

---

## 리스크와 완화

| 리스크 | 심각도 | 완화 |
|--------|--------|------|
| SDK API 변경이 레시피/레퍼런스와 drift | 중요 | 레시피 스니펫을 컴파일/테스트로 CI 검증(후속), capability를 `cmd/e2e`에 연동 |
| MCP Go SDK 선택 오판 | 권장 | ADR-0006로 라이브러리 확정, 얇은 어댑터로 교체 여지 확보 |
| 지식이 SDK 버전과 어긋남 | 중요 | 벡터/스펙 `go:embed` + SDK 버전 핀으로 동기 버저닝 |
| 실행형 tool이 키/서명을 다룸 | 중요 | 서버는 **로컬 개인키 입력을 저장하지 않음**. 결정형 도출·인코딩·검증만. 실서명은 소비 측 SDK에서 |

---

## 착수 전 확정 필요 (ADR-0005 Open Decisions)

1. 배치: 별도 `accounts-mcp`(권장) vs `cmd/mcp` in-repo.
2. MCP Go SDK 선택 → ADR-0006.
3. 검색: 키워드 우선(권장) vs 초기 임베딩.
4. 호스팅: stdio 전용(권장) vs HTTP 병행.
