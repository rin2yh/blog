+++
date = '2026-12-30T11:24:21+09:00'
draft = false
title = 'Rex Terminalでmulti-agent-shogunを再現してみた！'
categories = ['tech']
tags = ['Claude Code', 'Rex']
mermaid = true
+++

## はじめに

rex-shogunというClaude Codeのプラグインをつくりました。

https://github.com/rin2yh/claude-code-plugins/tree/main/plugins/rex-shogun

[multi-agent-shogun](https://github.com/yohey-w/multi-agent-shogun)を、tmuxの代わりにターミナルのRexで再現します。

作ったきっかけはRexでマルチエージェントのオーケストレーションができるという噂を聞いたことです。それならshogunもRexで動かせそうで、試すと面白そうだと思いました。ちょうど手元に重いタスクがあったので、この組み合わせでどうなるかを見てみることにしました。

本稿ではrex-shogunの仕組みと構成を紹介します。

## 仕組みと構成

rex-shogunはターミナルのRex上に、将軍・家老・軍師・足軽という役割のClaude Codeを並べて動かし、書状（ファイル）でやり取りさせます。

```mermaid
flowchart LR
    tono["殿（私）"]
    subgraph rex["Rexの隊列用セッション"]
        subgraph honjin["honjinウィンドウ"]
            shogun["将軍"]
        end
        subgraph jinchi["jinchiウィンドウ"]
            karo["家老"]
            gunshi["軍師"]
            ashigaru["足軽（複数）"]
        end
    end
    tono <-->|"依頼・報告"| shogun
    shogun <-->|"書状"| karo
    karo <-->|"書状"| gunshi
    karo -->|"書状（任務）"| ashigaru
    ashigaru -->|"書状（完了報告）"| gunshi
```

`/rex-shogun:deploy -n 3` で出陣すると、足軽3人の隊列がこの形で並びます。

### 役割

役割はmulti-agent-shogunと同じです。将軍が殿（私）の依頼を受け、家老が任務に分けて割り振り、足軽が実行します。軍師は分析や設計と、足軽の成果の検分を受け持ちます。その仕組みは、次の図解の記事が分かりやすいです。

https://qiita.com/ditchcrimson/items/75a788bf48739eca5a9a

### multi-agent-shogunとの違い

役割は同じですが、隊列を動かす土台と、書状や戦況板の扱いを変えています。

| | multi-agent-shogun | rex-shogun |
| --- | --- | --- |
| 隊列を動かす場所 | tmux | Rex |
| 書状の形式 | YAML | Markdown |
| 書状が届いたとき | 常駐プロセスがファイルの変更を見つけて宛先を起こす | 書状を送るコマンドがそのまま宛先を起こす |
| 戦況板の見方 | `dashboard.md` をエディタなどで開く | ターミナルの横の戦況ペインに出る |

### 使っているRexの仕組み

隊列の操作には、Rexの `rex` コマンドを使っています。

| やること | 使っている仕組み |
|---|---|
| 隊列を並べる | `rex new`・`rex window new`・`rex split` |
| 宛先を指定する | ブロックのラベル |
| 相手を起こす | `rex capture`・`rex send`・`rex send-key` |
| 様子を知る | ブロックの `program_status` |

`rex` コマンドの基本的な使い方は、[Rexの公式ドキュメント](https://www.superlogical.com/rex/docs/automate/cli)にまとまっています。

通知は相手の入力欄が空のときだけ打ち込み、それ以外は裏で打ち直します。取りこぼした分は、ターンの終わりにフックが知らせます。

役割はClaude Codeのスキルで渡します。各ブロックの `claude` は最初のプロンプトで `/rex-shogun:shogun` を実行し、スキルの中で自分の役の手引きを読みます。

### 戦況ペイン

戦況ペインはClaude Codeのmod（プラグインのhooksモジュール）として作っています。ターミナルの横に開くペインで、隊列の顔ぶれと戦況板（`dashboard.md`）を5秒ごとに読み直して描きます。戦況板はmulti-agent-shogunと同じく、家老が状況をまとめるファイルです。

![見出しと入力欄のある戦況ペイン](pane-evolved.png)

ペインから将軍へ新しい依頼を送ることも、将軍に判断を求められたときに答えることもできます。

## おわりに

噂で聞いたRexのマルチエージェントを、multi-agent-shogunの再現という形で試してみました。

shogunのインパクトはやはり大きく、自分の手で動かしてみてよかったです！

戦況ペインを一晩で直し続けた記録は、別の記事にまとめます。

最後まで読んでいただき、ありがとうございました！

## 参考文献

- [rex-shogun](https://github.com/rin2yh/claude-code-plugins/tree/main/plugins/rex-shogun)
- [Claude Code](https://claude.com/product/claude-code)
- [Extend Claude with skills - Claude Code Docs](https://code.claude.com/docs/en/skills)
- [Hooks reference - Claude Code Docs](https://code.claude.com/docs/en/hooks)
- [Mods overview - Claude Code Docs](https://code.claude.com/docs/en/plugins/mods/overview)
- [Rex](https://www.superlogical.com/rex)
- [tmux](https://github.com/tmux/tmux)
- [multi-agent-shogun](https://github.com/yohey-w/multi-agent-shogun)
- [Claude Code を10体並べて「AI部下」にする multi-agent-shogun の仕組みを図解する](https://qiita.com/ditchcrimson/items/75a788bf48739eca5a9a)
- [The CLI · Rex Docs](https://www.superlogical.com/rex/docs/automate/cli)
