# ADR-0005: 코드 지식화 + MCP 서버 전략

## Status

Proposed (2026-07-26) — E(지식화 + MCP 서버) 착수 전 설계 결정. 구현은 후속. ADR-0001(clean-room)·ADR-0002(repo 토폴로지)와 정합.

## Context

이 프로젝트의 최종 목표는 go-stablenet 위에서 코드를 구현하는 **AI 에이전트 팀**이 accounts SDK를 정확·효율적으로 쓰도록 돕는 것이다. 에이전트가 매번 프로토콜 지식을 스스로 재도출하면(특히 비표준 `0x16` 이중서명, `Extra` 비트필드, 네이티브-가스 모델, no-Cancun으로 인한 `0x03` 거부) 오류가 잦다. 이를 **MCP 서버**로 노출해 권위 있는 답과 검증된 코드를 제공한다.

핵심 자산은 이미 상당수 존재한다: `docs/spec/protocol/v0/*`, `conformance/vectors/core.json`(정본 골든 벡터), ADR 5종, capability 매트릭스(`cmd/e2e`). 지식화는 "무에서 창조"가 아니라 **기존 자산을 MCP-소비 가능한 형태로 조직·색인하고 빈 곳(API 레퍼런스·레시피·gotcha)을 채우는 작업**이다.

## Decision

**권장: SDK에 의존하는 별도 저장소 `0xmhha/accounts-mcp`(Go)로 구현하고, 정적 지식은 MCP `resources`로, 동적·검증형 헬퍼는 SDK로 뒷받침되는 `tools`로 노출한다. 검색은 키워드 우선(1차), 임베딩은 후속. 전송은 stdio(1차).**

1. **언어 = Go.** 서버가 `github.com/0xmhha/accounts` 모듈을 직접 import → 주소 도출·인코딩·다이제스트·capability 같은 답을 **실제 SDK로 실행해 반환**(환각이 아닌 ground truth). 에이전트가 쓸 코드와 동일 소스.
2. **배치 = 별도 저장소.** MCP 프레임워크·배포·릴리스 주기가 SDK와 다르므로, SDK를 의존성-경량으로 유지(ADR-0001/0002 정신)하기 위해 분리. SDK는 published 모듈로 소비.
3. **표면 = resources + tools.**
   - resources: 프로토콜 스펙, ADR, 골든 벡터, capability 매트릭스, API 레퍼런스(정적, 버전은 SDK와 동기).
   - tools: `search_knowledge`(핵심 효율 도구), `explain_field`, `get_tx_recipe`, 그리고 SDK로 실행되는 검증형 `derive_address`/`encode_decode`/`validate_encoding`/`list_capabilities`.
4. **지식 정합.** 벡터·스펙은 accounts repo가 단일 소스. MCP 서버는 accounts 모듈을 통해 `go:embed`된 벡터/스펙을 읽어 **SDK 버전과 함께 버저닝**(drift 차단, ADR-0002 벡터-동기 원칙 확장).
5. **검색 단계화.** 1차는 마크다운 코퍼스에 대한 키워드/섹션 색인(무거운 의존성 없음). 임베딩 기반 시맨틱 검색은 후속에서 필요 시 추가.

## Consequences

### Positive
- 실행형 tool이 실제 SDK로 뒷받침 → 에이전트가 검증된 사실(주소·인코딩·다이제스트·capability)을 받음. "효율 + 정확성" 요구 충족.
- 지식이 SDK 버전과 함께 버저닝 → 스펙-구현 drift 차단.
- SDK 의존성 경량 유지(MCP 프레임워크가 SDK에 침투하지 않음).

### Negative
- 저장소가 하나 더 늘어 릴리스/버전 핀 관리 부담(SDK 버전 ↔ MCP 서버 호환).
- 지식 코퍼스(API 레퍼런스·레시피)를 별도로 유지 → SDK 변경 시 갱신 규율 필요.

### Risks
- SDK API 변경이 레시피/레퍼런스와 어긋남 → capability/레시피를 conformance 벡터·`cmd/e2e`에 연동해 CI로 검출(후속).
- MCP Go SDK 생태계 미성숙/선택 리스크 → 1차에 라이브러리 선택을 ADR 후속으로 고정.

## Alternatives Considered

### accounts repo 내 `cmd/mcp`로 구현
- 장점: 저장소 하나, SDK와 원자적 버전 정합, 벡터 embed가 자연스러움.
- 단점: MCP 프레임워크 의존성이 SDK 모듈에 유입 → `go get github.com/0xmhha/accounts`가 무거워짐(ADR-0001 경량 원칙 위배). `go.mod` 오염은 모바일 빌드에서 이미 겪은 스멜.
- 채택 조건: 단일 저장소 운영을 최우선하고 SDK 의존성 무게를 감수하는 경우. 초기 프로토타이핑엔 유효하나 배포 단계에서 분리 권장.

### TypeScript로 MCP 서버 구현
- 장점: MCP SDK 생태계(TS)가 가장 성숙, `accounts-ts` 재사용.
- 단점: 실행형 tool을 TS SDK로 뒷받침하면 Go SDK가 정본인 상황과 어긋나고, `0x16`·`Extra` 검증을 두 언어로 이중 유지. Go가 노드 정합의 1차 기준.
- 채택 조건: 대상 팀이 순수 TS이고 Go 실행 백엔드가 불필요한 경우. 필요 시 후속에서 TS 프런트/Go 백엔드 분리 재평가.

## Open Decisions (사용자 확인 필요)

1. 배치: 별도 `accounts-mcp`(권장) vs `cmd/mcp` in-repo.
2. MCP Go SDK 선택: `modelcontextprotocol/go-sdk`(공식) vs `mark3labs/mcp-go` 등 — 의존성·성숙도 평가 후 ADR-0006로 고정.
3. 검색: 키워드 우선(권장) vs 초기부터 임베딩.
4. 호스팅: 로컬 stdio 전용(권장 1차) vs 팀 공유용 HTTP/SSE 병행.
