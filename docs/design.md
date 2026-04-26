# olefs — MS-CFB 라이브러리 설계 초안

> 상태: **초안 (draft)**. 본 문서는 구현이 시작되기 전의 설계 합의용 문서이며,
> 실제 구현이 진행되면서 변경/보강될 수 있습니다.

## 1. 목표

`olefs`는 [MS-CFB] *Compound File Binary File Format* 스펙을 준수하는
**읽기/쓰기 양방향** 라이브러리입니다.

- **Round-trip 보장**: 정상적인 CFB 파일을 열어 그대로 다시 저장하면
  바이트 단위까지는 아니더라도 의미적으로 동일한 트리/스트림이 보존되어야 한다.
- **Major Version 3 (섹터 512 B) 와 Major Version 4 (섹터 4096 B) 모두 지원**.
- **외부 의존성 최소화**: 표준 라이브러리 + `github.com/ElectricSaw/rbtree`만 사용.
- 현재 `olefs/olefs.go`의 `Header`/`Parser` 구조체는 placeholder 이며 본 설계로 대체된다.

## 2. MS-CFB 구조 요약

CFB 파일은 다음 다섯 가지 논리 구성요소로 이루어집니다.

| 구성요소        | 역할                                                                  |
| --------------- | --------------------------------------------------------------------- |
| Header          | 파일 메타데이터(시그니처, 섹터 크기, 루트 위치 등) — 항상 첫 512 B   |
| Sectors         | 헤더 이후를 `1 << SectorShift` 크기로 균등 분할한 단위                |
| FAT             | 일반 섹터의 다음 섹터 번호를 담는 Allocation Table                    |
| DIFAT           | FAT 섹터들의 위치 인덱스 (헤더에 109개 + 체인된 DIFAT 섹터)           |
| Mini FAT/Stream | `MiniStreamCutoff`(4096 B) 미만 스트림 전용의 64 B 단위 보조 영역    |
| Directory       | 128 B Directory Entry 의 배열 — **각 storage 의 자식들이 RB-Tree**  |

Directory Entry 의 `LeftSiblingID`, `RightSiblingID`, `ChildID`, `ColorFlag` 필드는
바로 그 RB-Tree 의 직렬화된 표현이며, 그래서 본 라이브러리도 디렉터리 관리에
실제 RB-Tree 자료구조(`github.com/ElectricSaw/rbtree`)를 사용합니다.

## 3. 패키지 / 파일 구조

작은 라이브러리이므로 단일 `olefs` 패키지를 유지하되, 책임별로 파일을 나눕니다.
필요해지면 차후에 `internal/...`로 분리합니다.

```
olefs/
├── olefs.go        # 공개 API: Open/Create/File/Storage/Stream
├── header.go       # 헤더 직렬화/역직렬화 + 검증
├── sector.go       # 섹터 단위 raw I/O, 섹터 번호 ↔ 파일 오프셋 변환
├── fat.go          # FAT/DIFAT 읽기/쓰기, 체인 traversal/할당/해제
├── minifat.go      # Mini FAT + mini stream (root entry 의 stream)
├── directory.go    # Directory Entry, RB-Tree 직렬화, 이름 비교
├── stream.go       # io.ReaderAt/io.Reader/io.Writer 어댑터
└── errors.go       # sentinel error 모음
```

테스트 파일은 동일 패키지에 `*_test.go` 로 두며, 스펙의 예제/엣지 케이스를
바이너리 픽스처(`testdata/`) 또는 코드로 합성한 fixture 로 검증합니다.

## 4. 공개 API 초안

설계 원칙:

1. **읽기와 쓰기는 단일 `*File` 타입으로 통합**한다 — `os.OpenFile`처럼 flag 로 모드 결정.
2. Storage 는 `fs.FS` 와 비슷한 트리 navigator 역할만 하고,
   실제 read/write 는 stream 핸들이 담당한다.
3. 사용자가 `Close()` 를 호출해야 더티 상태가 디스크에 flush 된다.
4. 모든 sentinel error 는 `errors.Is` 가능하도록 wrap 한다.

```go
package olefs

// 열기 모드.
const (
    ReadOnly  = 0          // 읽기 전용
    ReadWrite = 1 << iota  // 기존 파일 수정
    Create                 // 없으면 생성, 있으면 잘라냄
)

// 파일을 연다. ReaderAt 기반이라 파일 외에도 메모리 버퍼를 받을 수 있다.
func Open(path string) (*File, error)
func OpenFile(path string, flag int) (*File, error)
func New(rw ReadWriteSeekerAt, flag int) (*File, error)

type File struct { /* unexported */ }

// 루트 storage 를 돌려준다 — CFB 의 root entry 는 항상 존재.
func (f *File) Root() *Storage

// 디스크에 동기화한 뒤 닫는다.
func (f *File) Close() error
func (f *File) Flush() error

// ── Storage: 디렉터리 ─────────────────────────────────────────────
type Storage struct { /* unexported */ }

// 자식을 이름 정렬 순서대로 순회.
func (s *Storage) Each(fn func(Entry) error) error

// 이름으로 자식 조회. 없으면 ErrNotExist.
func (s *Storage) Open(name string) (Entry, error)
func (s *Storage) OpenStorage(name string) (*Storage, error)
func (s *Storage) OpenStream(name string) (*Stream, error)

// 자식 생성/삭제 (write 모드에서만 허용).
func (s *Storage) CreateStorage(name string) (*Storage, error)
func (s *Storage) CreateStream(name string) (*Stream, error)
func (s *Storage) Remove(name string) error

// ── Stream: 데이터 스트림 ────────────────────────────────────────
type Stream struct { /* unexported */ }

// io.Reader, io.Writer, io.Seeker, io.ReaderAt, io.WriterAt 를 모두 구현.
func (s *Stream) Read(p []byte) (int, error)
func (s *Stream) Write(p []byte) (int, error)
func (s *Stream) Seek(off int64, whence int) (int64, error)
func (s *Stream) ReadAt(p []byte, off int64) (int, error)
func (s *Stream) WriteAt(p []byte, off int64) (int, error)
func (s *Stream) Size() int64
func (s *Stream) Truncate(size int64) error
func (s *Stream) Close() error

// ── Entry: Storage 와 Stream 의 공통 메타 ────────────────────────
type Entry interface {
    Name() string
    IsStorage() bool
    Size() int64        // Storage 면 0
    CLSID() [16]byte
    Created() time.Time
    Modified() time.Time
}
```

## 5. 내부 자료구조

### 5.1 Sector layer (`sector.go`)

```go
type sectorID uint32      // 0xFFFFFFFA..0xFFFFFFFF 은 특수값
const (
    sectMaxRegular sectorID = 0xFFFFFFF9
    sectDIFAT      sectorID = 0xFFFFFFFC
    sectFAT        sectorID = 0xFFFFFFFD
    sectEndOfChain sectorID = 0xFFFFFFFE
    sectFree       sectorID = 0xFFFFFFFF
)

type sectorIO struct {
    rw     ReadWriteSeekerAt
    size   uint32  // 1 << SectorShift
}

func (s *sectorIO) read(id sectorID, buf []byte) error
func (s *sectorIO) write(id sectorID, buf []byte) error
func (s *sectorIO) offset(id sectorID) int64 // 헤더 + (id+1)*size
```

### 5.2 FAT / DIFAT (`fat.go`)

```go
type fat struct {
    sio   *sectorIO
    table []sectorID    // sector 번호 → 다음 sector 번호 (전체를 메모리 적재)
    free  []sectorID    // 빠른 할당을 위한 free list (지연 빌드)
    dirty bitset        // flush 시 다시 써야 하는 FAT 섹터들
}

func (f *fat) chain(start sectorID) []sectorID
func (f *fat) alloc(n int) []sectorID
func (f *fat) freeChain(start sectorID)
func (f *fat) flush() error
```

DIFAT 은 헤더의 109 슬롯과 별도로 체인된 DIFAT 섹터들을 합쳐 평탄한 인덱스로 관리.
FAT 섹터가 늘어나면 DIFAT 슬롯도 비례해서 추가/할당.

### 5.3 Mini FAT / Mini Stream (`minifat.go`)

`fat` 과 거의 같은 구조이지만:
- 단위가 64 B (mini sector).
- backing storage 가 root entry 의 일반 stream (=mini stream).
- 스트림 크기가 cutoff(4096 B) 미만이면 mini, 이상이면 일반 sector 사용.
  쓰기 도중 cutoff 를 넘으면 마이그레이션이 필요(자세한 동작은 §6.3).

### 5.4 Directory + RB-Tree (`directory.go`)

이 부분이 본 라이브러리에서 가장 까다로운 부분입니다.

**디스크 표현**: Directory Entry 배열. 각 storage 의 자식들은 RB-Tree 로 연결.
정렬 키는 이름이고, 비교 규칙은 스펙에서 명시:

> 1. **길이**가 짧은 쪽이 먼저
> 2. 길이가 같으면 **UTF-16 code unit 의 대문자 변환** 후 사전순

**메모리 표현**: 자식 트리는 `github.com/ElectricSaw/rbtree v0.0.1`
(패키지 `github.com/ElectricSaw/rbtree/rbtree`) 의 `*rbtree.Tree` 로 보관합니다.
업스트림 v0.0.1 의 공개 API 는 다음과 같습니다:

```go
type Color bool                              // red=true, black=false
type Tree[K cmp.Ordered, V any] struct{ /* ... */ }
type Node[K cmp.Ordered, V any] struct {
    Key K; Value V; Color Color
    Parent, Left, Right *Node[K, V]
}
func New[K cmp.Ordered, V any]() *Tree[K, V]
func (t *Tree[K, V]) Insert(K, V)
func (t *Tree[K, V]) Delete(K) bool
func (t *Tree[K, V]) Search(K) *Node[K, V]
func (t *Tree[K, V]) Root() *Node[K, V]
func (t *Tree[K, V]) Size() int
func (t *Tree[K, V]) InOrder(func(K, V))
```

#### 5.4.1 합성 키(synthetic key)

라이브러리는 `cmp.Ordered` 키만 받기 때문에 CFB 의 길이-우선 + 대문자
폴딩 비교를 직접 함수로 줄 수 없습니다. 대신 Go 의 자연스러운 문자열
(byte 사전순) 비교가 그 규칙과 정확히 일치하도록 **합성 string 키**를
만듭니다:

```go
// makeDirKey: 길이(2 byte BE) || foldedUTF16(name)(BE) 를 string 으로 묶음.
// 결과:
//   - 짧은 이름이 항상 우선 (길이 prefix)
//   - 같은 길이면 폴딩된 UTF-16 code unit 의 lex 순
func makeDirKey(name []uint16) string {
    var b [2]byte
    binary.BigEndian.PutUint16(b[:], uint16(len(name)))
    out := make([]byte, 0, 2+2*len(name))
    out = append(out, b[:]...)
    for _, u := range foldUTF16(name) { // 스펙 §2.6.4 의 대문자 폴딩
        out = append(out, byte(u>>8), byte(u))
    }
    return string(out)
}

func foldUTF16(in []uint16) []uint16 // 스펙이 명시한 case-folding 결과
```

따라서 storage 별 자식 트리의 정적 타입은:

```go
type dirTree = rbtree.Tree[string, *dirEntry]
```

#### 5.4.2 메모리 모델

```go
type dirEntry struct {
    raw   [128]byte    // 직렬화된 원본 (round-trip 보존용)
    sid   uint32       // SID — Directory 배열에서의 인덱스
    name  []uint16
    typ   byte         // 0=unknown, 1=storage, 2=stream, 5=root
    color rbtree.Color // load/flush 시 ColorFlag 와 변환
    clsid [16]byte
    state uint32
    ctime, mtime uint64
    startSect sectorID
    streamSize uint64

    parent   *dirEntry
    children *dirTree // storage(또는 root) 인 경우만 비어있지 않음
}

type directory struct {
    sio     *sectorIO
    fat     *fat
    entries []*dirEntry  // SID 인덱스
    root    *dirEntry    // SID 0
    dirty   bool
}

func (d *directory) load() error
func (d *directory) flush() error
func (d *directory) lookup(parent *dirEntry, name []uint16) *dirEntry
func (d *directory) insert(parent *dirEntry, e *dirEntry)
func (d *directory) remove(parent *dirEntry, e *dirEntry)
```

#### 5.4.3 Round-trip 의미

스펙은 디스크 트리가 **유효한 RB-Tree** 임만 요구하지, 특정 회전 형태를
요구하지 않습니다. 따라서:

- **load**: 디스크의 ChildID → Left/Right 링크를 따라 in-order 순회로 자식들을
  꺼낸 뒤, 새 `rbtree.Tree` 에 다시 `Insert` 합니다. 결과 트리의 **모양은
  달라질 수 있어도** 의미적으로는 동일합니다 (semantic round-trip).
- **flush**: 메모리 트리의 `Root()` 부터 DFS 로 SID 를 부여 (compact array
  layout) 한 뒤, 각 노드의 `Color` / `Left` / `Right` 를 해당 dirEntry 의
  ColorFlag / LeftSiblingID / RightSiblingID 로 직렬화합니다. 부모의
  ChildID 는 자식 트리의 `Root()` SID 입니다. 잎(`nil`) 은 NOSTREAM
  (`0xFFFFFFFF`) 으로 인코딩.

#### 5.4.4 Color 변환

| spec ColorFlag (1 byte) | rbtree `Color` |
| ----------------------- | -------------- |
| `0` (red)               | `true`         |
| `1` (black)             | `false`        |

즉 `colorByte = func(c Color) byte { if c { return 0 }; return 1 }`.

#### 5.4.5 왜 라이브러리를 쓰는가

- 스펙은 자식 컬렉션이 균형 RB-Tree 임을 요구. 직접 구현하면 회전/색상
  유지 로직을 처음부터 짜야 하고 버그 위험이 크다.
- 회전·색상은 메모리 상에서만 일어나고, 직렬화 시점에는 in-order traversal
  + 각 노드의 `Color`/`Left`/`Right` 만 보면 충분하다.
- 즉 `rbtree.Tree` 의 노드를 디스크 표현으로 매핑하는 얇은 어댑터만 필요.

### 5.5 Stream (`stream.go`)

스트림은 두 가지 backing 중 하나를 가짐:

- **Regular stream**: `fat.chain(startSect)` 으로 sector 번호 슬라이스를 얻고,
  `sectorIO` 로 직접 read/write.
- **Mini stream**: 위와 동일하지만 backing 이 mini sector + mini FAT.

`Stream` 은 (chain 슬라이스, current offset, dirEntry 핸들) 세 가지로 표현되며,
크기 변경 시 chain 을 늘리거나 줄이는 동작을 fat/minifat 에 위임합니다.

## 6. 주요 시나리오

### 6.1 읽기 (Open → Read stream)

1. 처음 512 B 를 읽어 `header` 채움. 시그니처/Major Version/Sector Shift 검증.
2. DIFAT → FAT 전체를 메모리에 로드.
3. `FirstDirectorySectorLocation` 부터 directory chain 을 따라 모든 entry 로드.
4. RB-Tree 재구성: 각 storage 의 자식들을 `LeftSiblingID/RightSiblingID/ChildID`
   를 따라 traverse 하면서 `rbtree.Tree` 에 in-order 로 삽입.
5. `Open(name)` → 부모 storage 의 `rbtree.Tree` 에서 lookup → `*Stream` 반환.

### 6.2 쓰기 (Create → Write stream → Close)

1. Header/FAT/DIFAT/Directory 를 in-memory 로 빈 상태로 초기화. Root entry 1개만 존재.
2. `CreateStream("Foo")` → directory 에 새 entry 추가, RB-Tree 에 insert.
3. `stream.Write(data)` → 필요한 만큼 fat (또는 minifat) 에서 sector alloc,
   sectorIO 로 기록. 마지막에 dirEntry 의 `streamSize` 업데이트.
4. `Close()` → directory.flush (RB-Tree → 디스크 필드), fat.flush, header.flush 순.

### 6.3 cutoff 경계 마이그레이션

쓰기 도중 mini → regular 또는 그 반대로 전환되어야 하는 경우, 호출은:

```
stream.Write   → stream.growTo(newSize)
              → if crosses cutoff: minifat → fat 으로 데이터 복사
                                  (또는 반대 방향)
              → 기존 chain 해제, 새 chain 의 첫 sector 를 dirEntry 에 기록
```

이 로직은 stream.go 에 캡슐화하고, fat/minifat 자체는 변환을 모르게 한다.

## 7. 에러 처리

`errors.go` 에 sentinel 모음. 모두 `errors.Is` 가능.

```go
var (
    ErrInvalidSignature  = errors.New("olefs: invalid CFB signature")
    ErrUnsupportedVersion= errors.New("olefs: unsupported major version")
    ErrCorrupt           = errors.New("olefs: corrupt structure")
    ErrNotExist          = errors.New("olefs: entry does not exist")
    ErrExist             = errors.New("olefs: entry already exists")
    ErrIsStorage         = errors.New("olefs: entry is a storage, not a stream")
    ErrIsStream          = errors.New("olefs: entry is a stream, not a storage")
    ErrReadOnly          = errors.New("olefs: file opened read-only")
    ErrClosed            = errors.New("olefs: file is closed")
)
```

내부 함수는 `fmt.Errorf("...: %w", ErrXxx)` 로 컨텍스트를 덧붙인다 —
호출자는 `errors.Is(err, olefs.ErrCorrupt)` 같은 식으로 판별.

## 8. 테스트 전략

- **유닛**: header/fat/minifat/directory 각각의 직렬화 → 역직렬화 round-trip.
- **RB-Tree 직렬화**: 임의 순서로 N 개 엔트리 삽입/삭제 후 직렬화 → 다시 로드,
  in-order 결과가 동일한지.
- **fixture round-trip**: 실제 `.doc`/`.msg`/`.xls` 등 외부 CFB 파일을 testdata
  에 넣고, Open → 모든 stream traverse → Close → 다시 Open 했을 때 트리 구조와
  스트림 내용이 동일한지.
- **fuzz**: header 입력 + FAT 입력에 `testing.F` fuzz 적용 — panic 없이
  `ErrCorrupt` 로 끝나는지.

## 9. 후속 작업 (이 문서 다음 단계)

1. ~~`github.com/ElectricSaw/rbtree` API 확인 후 어댑터 인터페이스 §5.4 에 추가.~~
   **완료** — v0.0.1 으로 의존성 추가 (`go.mod` 의 `require ... // indirect`
   는 첫 import 가 들어오는 시점에 자동 promote 됨).
2. `header.go` 부터 실제 구현 + 테스트 (현재 placeholder 제거).
3. `sector.go` → `fat.go` → `directory.go` → `stream.go` → `minifat.go` 순서.
4. README 와 `main.go` 의 데모를 새 API 에 맞춰 갱신.

---

**참고 문서**: `references/[MS-CFB] Compound File Binary File Format.pdf`
(특히 §2.1 Compound File Sector Numbers, §2.2 Compound File Header, §2.6 Compound
File Directory Sectors, §2.6.4 Red-Black Tree).
