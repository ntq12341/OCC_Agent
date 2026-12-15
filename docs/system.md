# Kiến trúc hệ thống OCC Agent

## 1. Core và module nghiệp vụ

```mermaid
---
config:
  themeVariables:
    fontSize: 10px
  flowchart:
    useMaxWidth: true
    nodeSpacing: 32
    rankSpacing: 36
    padding: 14
---
flowchart TB
    U["Người dùng<br/>Web · SketchUp"] <-->|"Yêu cầu và kết quả"| C["Core<br/>Định tuyến · Bộ nhớ · Quyền<br/>Điều phối action"]
    C <-->|"Ngữ cảnh và đề xuất"| L["Model"]
    C <-->|"Hợp đồng và kết quả"| M["Module nghiệp vụ<br/>Tài liệu · Skills<br/>Action · Kiểm kết quả"]
    C <-->|"Hiện trạng và thao tác<br/>qua bộ kết nối"| E["Môi trường làm việc<br/>SketchUp · Tệp · API"]
    classDef main fill:#dbeafe,stroke:#3b82f6,color:#172554,stroke-width:2px
    class C,M main
```

Mỗi module, như mặt bằng, dựng hình, xuất code hay báo giá, khai báo cấu hình, dữ kiện cần có và action. Module cũng phụ trách ba phần sau.

- **Tài liệu** cung cấp quy tắc, tiêu chuẩn và ví dụ để tra cứu khi làm việc.
- **Skills** hướng dẫn cách thực hiện các tác vụ lặp lại, gồm các bước và cách dùng tool.
- **Validate kết quả** kiểm đầu ra theo tiêu chí nghiệp vụ và trả kết luận kèm bằng chứng hoặc phần còn thiếu.

Core chọn tài liệu và skills phù hợp với công việc, gọi module kiểm đầu ra trước khi ghi nhận nghiệm thu, rồi chuyển kết quả đã kiểm cho module tiếp theo khi cần. [Thiết kế harness](harness.md)

## 2. Bộ nhớ nằm ở đâu?

```mermaid
flowchart LR
    S[("Trạng thái theo mã công việc<br/>Quyết định · Phiên bản · Biên nhận")] <--> C["Core<br/>Chọn dữ kiện cần dùng"]
    H[("Lịch sử hội thoại<br/>Lượt liên quan · Tóm tắt")] --> C
    P[("Thiết lập dùng lại<br/>Tùy chọn người dùng · Cấu hình nơi làm việc")] --> C
    C <-->|"Đọc hiện trạng qua bộ kết nối"| E["Môi trường làm việc<br/>Tài liệu mở · Lựa chọn · Phiên bản"]
    C --> L["Ngữ cảnh cho lượt hiện tại"]
```

Core lưu quyết định, biên nhận và kết quả validate vào bộ nhớ. Qua bộ kết nối, Core đọc hiện trạng như tài liệu đang mở, lựa chọn hiện tại, phiên bản và quyền của phiên. Core dùng hiện trạng để chọn module hoặc tool phù hợp và kiểm lại đích trước khi ghi.

## 3. Từ tool đến action

```mermaid
sequenceDiagram
    participant L as Model
    participant C as Core
    participant M as Module nghiệp vụ
    participant E as Môi trường làm việc
    opt Có kết nối môi trường
        C->>E: Đọc hiện trạng phiên
        E-->>C: Tài liệu, phiên bản và khả năng hiện có
    end
    C->>L: Cung cấp tool khả dụng
    L->>C: Gọi tool với tham số
    Note over C: Kiểm schema, quyền, đích và phiên bản.<br/>Lưu mã yêu cầu trước thao tác ghi.
    C->>M: Điều phối action
    M->>C: Yêu cầu thao tác qua bộ kết nối
    C->>E: Thực thi trên tài nguyên đã chọn
    alt Có kết quả
        E-->>C: Trả kết quả thao tác
        C-->>M: Chuyển kết quả cho module
        M-->>C: Kết quả action và biên nhận
        opt Có đầu ra để nghiệm thu
            C->>M: Yêu cầu validate đầu ra công việc
            M-->>C: Kết luận và bằng chứng kiểm tra
        end
        Note over C: Lưu và báo kết quả
    else Mất phản hồi sau thao tác ghi
        Note over C,E: Đối chiếu biên nhận hoặc đọc lại hiện trạng trước khi gửi lại
    end
```

**Tool** là giao diện model gọi. **Action** có thể chạy trong module hoặc dùng bộ kết nối của Core như trong sơ đồ. Ví dụ, `floorplan.apply` áp dụng bản thử đã chọn vào đúng phiên bản mô hình.

## 4. Cài đặt và kết nối nơi làm việc

```mermaid
flowchart TD
    C["Cài Core<br/>Kết nối model, kho trạng thái và giao diện"]
    M["Đăng ký module<br/>Kiểm tương thích, bật module và nạp cấu hình"]
    B["Kết nối môi trường<br/>Cài tích hợp SketchUp hoặc cấu hình kho tệp và API"]
    S["Mở phiên<br/>Core đọc hiện trạng và kiểm quyền"]
    T["Bật tool phù hợp<br/>Theo module, kết nối và tài liệu hiện hành"]
    C --> M --> B --> S --> T
    T -->|"Đổi tài liệu hoặc kết nối"| S
```

Core áp dụng cấu hình từ module, nơi làm việc và công việc. Khi người dùng chuyển từ SketchUp sang web, Core mở lại cùng công việc. Action cần mô hình đang mở vẫn cần kết nối đến đúng tài liệu.
