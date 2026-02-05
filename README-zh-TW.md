# issue2md

一個命令列和網頁工具，用於將GitHub issue、discussion或pull request轉換為Markdown格式檔案。

>此儲存庫中的大部分內容是由人工智慧生成的!

## 命令列模式

### 安裝issue2md命令列工具

```
$ go install github.com/bigwhite/issue2md/cmd/issue2md@latest
```

### 將 Issue/Discussion/Pull Request 轉換為Markdown

```
用法: issue2md [flags] url [markdown-file]
參數:
  url            要轉換的GitHub issue、discussion或pull request的URL。
  markdown-file  (可選) 輸出的Markdown檔案。
標誌:
  -enable-reactions
    	在輸出中包含reactions。
  -enable-user-links
    	在輸出中包含評論者的profile連結
```

## 網頁模式

### 安裝並執行issue2md web

#### 基於Docker映像檔執行(推薦)

```
$docker run -d -p 8080:8080 bigwhite/issue2mdweb
```

#### 從原始碼建構安裝

```
$ git clone https://github.com/bigwhite/issue2md.git
$ make web
$ ./issue2mdweb
伺服器正在執行於 http://0.0.0.0:8080
```

### 將內容轉換為 Markdown

在瀏覽器中開啟 localhost:8080：

![](./screen-snapshot.png)

輸入您想要轉換的 issue、discussion 或 pull request 的URL，然後點擊「Convert」按鈕！
