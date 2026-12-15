# Harness cho agent hỗ trợ công việc

Agent hỗ trợ hỏi đáp, đề xuất giải pháp và thực hiện công việc qua hội thoại. Người dùng có thể trao đổi trên web, trong SketchUp hoặc qua giao diện khác có kết nối phù hợp. Đầu ra có thể là câu trả lời, mô hình, mặt bằng, tệp code hoặc báo giá. Đây là thiết kế harness dùng chung. Các khả năng cụ thể trong tài liệu là ví dụ thiết kế và phụ thuộc vào module, công cụ và quyền của từng phiên.

## 1. Giao diện, nghiệp vụ và khả năng thực thi

| Thành phần | Vai trò | Ví dụ |
| --- | --- | --- |
| **Giao diện** | Nhận yêu cầu, hiển thị phương án và cho người dùng phản hồi hoặc xác nhận | Chat web, panel SketchUp |
| **Module nghiệp vụ** | Hiểu yêu cầu của từng bài toán, lập phương án và xác định cách kiểm đầu ra | Dựng hình, mặt bằng, xuất code, báo giá |
| **Môi trường và công cụ** | Cung cấp dữ liệu và thực hiện thao tác theo kết nối, quyền và trạng thái của phiên | Tài liệu SketchUp đang mở, kho tệp, bộ kiểm mặt bằng, nguồn đơn giá |

Giao diện cho biết người dùng đang trao đổi ở đâu. Khả năng thực thi phụ thuộc vào kết nối và quyền hiện có. Ví dụ, chat web có thể đề xuất cách sửa mô hình và tạo bản xem trước nếu có bộ dựng phù hợp. Để ghi vào bản vẽ đang mở, phiên cần kết nối đến đúng tài liệu và có quyền thực thi thao tác đó.

## 2. Năm hệ thống con của harness

Lõi hội thoại dùng chung điều phối công việc. Mỗi module cung cấp hợp đồng công cụ, dữ kiện cần có và tiêu chí nghiệm thu theo nghiệp vụ. Cấu trúc này áp dụng [mô hình năm hệ thống con](2concept.md).

| Hệ thống con | Trách nhiệm |
| --- | --- |
| **1. Chỉ dẫn** | Lõi quy định cách hiểu yêu cầu, dùng nguồn, hỏi lại và xử lý thay đổi. Module bổ sung quy tắc nghiệp vụ. Ví dụ, khi lập báo giá, phải biết phương án, phạm vi tính và nguồn đơn giá đang dùng. |
| **2. Công cụ** | Harness cung cấp các action khả dụng trong phiên, cùng tham số, loại tác động và điều kiện sử dụng. Lớp thực thi kiểm action trước khi chạy. Ví dụ có công cụ đọc mô hình, dựng bản thử, tạo tệp code hoặc tính báo giá. |
| **3. Môi trường** | Xác định giao diện, kết nối, quyền và tài nguyên hiện hành. Kiểm đúng tài liệu, đầu vào và phiên bản tại thời điểm thao tác. Ví dụ, SketchUp có ngữ cảnh chỉnh sửa đang mở, còn báo giá phụ thuộc vào bảng giá có hiệu lực. |
| **4. Trạng thái** | Giữ mục tiêu, ràng buộc đã chốt, phương án, đối tượng hoặc tệp liên quan, kết quả từng bước và biên nhận. Khi đầu ra bước trước thay đổi, harness nhận diện đầu ra phụ thuộc cần kiểm lại. |
| **5. Phản hồi và kiểm chứng** | Trả kết quả tool về lõi để điều phối bước tiếp theo. Xác minh theo tiêu chí của module và báo phần đã kiểm, phần vướng hoặc còn chờ đối chiếu. Sau lỗi vận chuyển của thao tác ghi, đối chiếu trước khi thử lại. |

```mermaid
flowchart LR
    I["Chỉ dẫn lõi<br/>và quy tắc module"] --> A["Agent và lõi hội thoại"]
    S["Trạng thái công việc"] --> A
    A --> T["Công cụ khả dụng"]
    T --> E["Môi trường thực thi"]
    E --> F["Kết quả và kiểm chứng"]
    F --> A
    F --> S
```

## 3. Bản đồ thông tin của agent

Hai bản đồ dưới đây áp dụng cách tiếp cận trong [3map.md](3map.md). Bản đồ hệ thống dẫn tới quy tắc, module và hợp đồng. Bản đồ theo lượt dẫn tới dữ liệu và hành động mà agent có thể dùng ngay.

### Thông tin đến agent bằng cách nào?

```mermaid
flowchart LR
    R["Repo và module"] --> A["Chỉ dẫn và hợp đồng"]
    K["Knowledge đã publish"] --> B["Danh mục và đọc theo ID"]
    U["Hội thoại và biên nhận"] --> C["Trạng thái công việc"]
    E["Mô hình, tệp hoặc dữ liệu nghiệp vụ"] --> D["Công cụ đọc hiện trạng"]
    A --> M["Agent trong lượt hiện tại"]
    B --> M
    C --> M
    D --> M
```

Hội thoại cho biết người dùng đã chốt gì. Module cho biết có thể làm gì và kiểm thế nào. Công cụ cung cấp dữ liệu hiện hành. Knowledge cung cấp hướng dẫn và căn cứ khi cần.

### Một phiên mới có tự tìm được đường làm việc không?

```mermaid
flowchart LR
    Q1["Agent làm được gì?"] --> A1["Khả năng và quyền của phiên"]
    Q2["Việc này thuộc đâu?"] --> A2["Module và nguồn liên quan"]
    Q3["Thực hiện thế nào?"] --> A3["Action, đầu vào, tiền điều kiện"]
    Q4["Kiểm thế nào?"] --> A4["Tiêu chí nghiệm thu"]
    Q5["Đang ở bước nào?"] --> A5["Tiến độ, hiện trạng và biên nhận"]
    A1 --> G["Bắt đầu đúng việc"]
    A2 --> G
    A3 --> G
    A4 --> G
    A5 --> G
```

Với yêu cầu sửa vật thể, phiên mới cần tìm đúng module, tài liệu và đối tượng. Với yêu cầu lập báo giá trên web, phiên mới cần tìm đúng phương án, nguồn khối lượng và bảng giá. Nếu thiếu dữ kiện có thể làm đổi kết quả, agent tự đọc phần công cụ có thể cung cấp rồi hỏi người dùng về phần còn thiếu.

## 4. Vòng xử lý một yêu cầu

1. **Hiểu yêu cầu.** Xác định người dùng muốn hỏi, xem phương án, tạo đầu ra mới hay sửa kết quả đã có.
2. **Tìm đường thực hiện.** Chọn module, đọc dữ liệu có sẵn và kiểm khả năng kết nối. Nếu yêu cầu có nhiều bước, xác định đầu ra nào của bước trước là đầu vào của bước sau.
3. **Lập và kiểm phương án.** Dùng đúng ràng buộc đã chốt. Hỏi lại khi cần quyết định về đối tượng, phạm vi hoặc giả định có ảnh hưởng đáng kể.
4. **Thực hiện trong phạm vi được phép.** Yêu cầu xem thử dừng ở bản thử. Yêu cầu áp dụng trỏ tới đúng phiên bản đã chốt. Nếu phải mở rộng phạm vi hoặc thay đổi điều kiện đã thống nhất, lấy quyết định của người dùng trước khi ghi.
5. **Xác minh và trả kết quả.** Kiểm theo từng đầu ra. Ghi lại kết quả đã xác minh, phần còn thiếu và căn cứ để người dùng sửa tiếp.


```mermaid
---
config:
  flowchart:
    useMaxWidth: true
    nodeSpacing: 20
    rankSpacing: 24
    padding: 8
---
flowchart TB
    U["Nhận yêu cầu hoặc phản hồi<br/>Ghép với công việc và công cụ khả dụng"]
    U --> Q["Hỏi đáp<br/>Tra nguồn khi cần rồi trả lời"]
    U --> R["Đo hoặc khảo sát<br/>Đọc mô hình và trả số liệu"]
    U --> P["Đề xuất, tạo hoặc sửa<br/>Đọc dữ kiện và lập phương án"]
    P --> V["Rà dữ kiện, ràng buộc và quyền ghi"]
    V --> H["Thiếu dữ kiện<br/>Hỏi người dùng rồi tiếp tục"]
    V --> L["Vướng ràng buộc<br/>Thử cách khác hoặc báo vướng"]
    V --> C["Tư vấn hoặc chờ chốt<br/>Trả phương án hoặc lấy xác nhận"]
    V --> E["Có quyền ghi<br/>Kiểm hiện trạng, thực thi và xác minh"]
```


```mermaid
stateDiagram-v2
    state "Hiểu yêu cầu và khảo sát" as Intake
    state "Chờ dữ kiện hoặc lựa chọn" as Waiting
    state "Có phương án" as Planned
    state "Đang thực thi" as Executing
    state "Chờ đối chiếu" as Reconcile
    state "Đã xác minh" as Verified
    state "Cần xử lý lỗi hoặc lập lại" as Blocked
    [*] --> Intake
    Intake --> Waiting: Thiếu quyết định
    Waiting --> Intake: Người dùng trả lời
    Intake --> Planned: Đủ dữ kiện
    Planned --> Intake: Đổi yêu cầu hoặc trạng thái mô hình
    Planned --> Executing: Có yêu cầu ghi hợp lệ
    Executing --> Verified: Commit và đọc lại đạt
    Executing --> Reconcile: Mất phản hồi hoặc chưa xác minh
    Executing --> Blocked: Action bị từ chối hoặc bị hủy
    Reconcile --> Verified: Đọc lại khớp
    Reconcile --> Blocked: Phát hiện khác biệt
    Blocked --> Intake: Có cơ sở để tiếp tục
    Verified --> Intake: Yêu cầu sửa tiếp hoặc đã Undo
```


## 5. Duy trì ngữ cảnh qua nhiều lượt

### Vòng đời công việc

```mermaid
flowchart LR
    I["Hiểu yêu cầu"] --> P["Có phương án hoặc cách thực hiện"]
    P --> E["Thực thi"]
    E --> V["Đã xác minh"]
    I -->|Thiếu quyết định| W["Chờ thông tin"]
    W --> I
    E -->|Chưa rõ kết quả| C["Chờ đối chiếu"]
    C -->|Xác nhận được| V
    C -->|Cơ sở đã đổi| I
```

### Phục hồi khi tiếp tục

Phục hồi trả lời câu hỏi **“để làm tiếp đúng việc, agent cần lấy lại và xác nhận gì?”** Khi quay lại sau gián đoạn, harness lấy lại công việc, quyết định và biên nhận. Sau đó, nó kiểm nguồn hiện hành phù hợp với bài toán, chẳng hạn mô hình, tệp code, phiên bản mặt bằng hoặc bảng giá. Một cuộc chat ngắn vẫn cần phục hồi nếu môi trường đã đóng hoặc dữ liệu đã thay đổi.

### Thu gọn khi hội thoại dài

Thu gọn trả lời câu hỏi **“lượt này model cần đọc bao nhiêu?”** Có thể thực hiện ngay trong một cuộc chat đang mở. Giữ các lượt gần nhất cần để hiểu yêu cầu, tóm tắt diễn biến cũ và giảm kết quả tool lặp lại. Những giá trị đã chốt, định danh và biên nhận vẫn được giữ chính xác trong trạng thái công việc.

Codex mô tả việc thay ngữ cảnh cũ bằng một tập mục nhỏ hơn. Claude Code tóm tắt hội thoại và cho phép chỉ định nội dung ưu tiên. Anthropic còn mô tả cách bỏ kết quả tool cũ theo quy tắc ở cấp API. Bản tóm tắt có thể giúp phục hồi diễn biến, còn hiện trạng cần lấy từ nguồn phù hợp với yêu cầu. [Codex agent loop](https://openai.com/index/unrolling-the-codex-agent-loop/) · [Claude Code](https://code.claude.com/docs/en/how-claude-code-works) · [Anthropic Context editing](https://platform.claude.com/docs/en/build-with-claude/context-editing)

```mermaid
flowchart LR
    H["Hội thoại cũ"] --> S["Tóm tắt diễn biến"] --> N["Lượt tiếp theo"]
    R["Các lượt gần nhất"] --> N
    W["Yêu cầu đã chốt và biên nhận"] --> N
    M["Hiện trạng từ công cụ"] -->|Đọc lại khi cần| N
```
