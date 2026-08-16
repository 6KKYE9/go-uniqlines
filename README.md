# go-uniqlines

日志里同一个报错刷了几百遍，或者复制粘贴 import 时在文件里留了一堆重复行——这种时候想看看到底有哪些不一样的内容，`uniq -u` 太简陋，还得保持原来的顺序。

这个工具去重但**保留首次出现的顺序**，还能顺便数数每行出现了几次：

```bash
cat app.log | go-uniqlines            # 去掉重复行，顺序不变
cat app.log | go-uniqlines -count     # 每行出现几次
cat doc.txt | go-uniqlines -keep-blank # 空行当段落保留，只去重别的
```

## 用法

```bash
go-uniqlines [选项]  < 文本
  -count        打印每行出现次数，不去重
  -keep-blank   保留空行（当段落分隔），只对其他行去重
```

从标准输入读，结果打到标准输出。

## 它跟 sort | uniq 的区别

`sort | uniq` 会打乱顺序，而且默认不保序。`go-uniqlines` 第一次遇到某行就留下，后面再出现直接丢，读一遍搞定。

`-keep-blank` 是一个我自己老需要的场景：有些文件靠空行分段，去重时不想把段落也并掉，开了它就只去重非空行。

## 当库用

`Unique(lines)` 去重保序，`CountDups(lines)` 计数，`UniqueKeepEmpty(lines)` 保留空行，`SplitLines(s)` 切行并剥掉 `\r`。
