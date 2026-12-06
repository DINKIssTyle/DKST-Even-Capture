# DKST Even Capture

<div align="center"><img src="docs/main.png"></div>

[English](#english) · [한국어](#한국어) · [简体中文](#简体中文) · [日本語](#日本語)

## English

1. Click **Project Folder** and select your EvenHub plugin folder.
2. Click **Run**.

The phone and glasses previews open side by side.



<details>
<summary>First-time setup, recording, and other controls</summary>

### First-time setup

Install [Node.js LTS](https://nodejs.org/en/download), which includes npm. Then install the official EvenHub Simulator in Terminal.

```sh
npm install -g @evenrealities/evenhub-simulator
```

To record video, install FFmpeg with [Homebrew](https://brew.sh/).

```sh
brew install ffmpeg
```

Reopen the app after installing the tools. If a project won’t start, check **Development Log** and confirm that its dependencies are installed and that `npm run dev` works in the selected folder.

### Other controls

- **Already running a plugin?** Enter its URL and click **Connect**.
- **Change the phone preview.** Choose **iPhone 17 Pro** or **Galaxy S26** in **Phone Preview**.
- **Control the glasses.** Use the on-screen buttons or click the glasses display and press ↑ / ↓ to move, Enter to tap, or Shift + Enter to double-tap. Hold Enter for a long press. A quick tap followed by holding Enter also works.
- **Record the glasses display.** Click **Record**, then **Stop** and **Save** to export a transparent ProRes 4444 MOV. If you cancel the save dialog, use **Save** to reopen it or **Discard** to discard the clip.
- **Switch themes.** Click **Light** or **Dark** in the upper-right corner.

</details>

## 한국어

1. **Project Folder**를 눌러 EvenHub 플러그인 폴더를 선택합니다.
2. **Run**을 누릅니다.

폰 화면과 안경 화면이 나란히 열립니다.

<details>
<summary>처음 설치, 녹화 및 기타 조작</summary>

### 처음 설치

npm이 포함된 [Node.js LTS](https://nodejs.org/en/download)를 설치한 뒤 터미널에서 공식 EvenHub Simulator를 설치합니다.

```sh
npm install -g @evenrealities/evenhub-simulator
```

영상을 녹화하려면 [Homebrew](https://brew.sh/)로 FFmpeg를 설치합니다.

```sh
brew install ffmpeg
```

설치가 끝나면 앱을 다시 엽니다. 프로젝트가 실행되지 않으면 **Development Log**를 확인하고, 선택한 폴더에 의존성이 설치되어 있고 `npm run dev`가 동작하는지 확인합니다.

### 기타 조작

- **플러그인이 이미 실행 중이라면** 주소를 입력하고 **Connect**를 누릅니다.
- **폰 미리보기를 바꾸려면** **Phone Preview**에서 **iPhone 17 Pro** 또는 **Galaxy S26**을 선택합니다.
- **안경을 조작하려면** 화면의 버튼을 누르거나 안경 화면을 클릭한 뒤 키보드를 사용합니다. ↑ / ↓로 이동하고, Enter로 탭, Shift + Enter로 더블 탭합니다. Enter를 길게 누르거나 탭 직후 다시 길게 눌러 롱탭할 수 있습니다.
- **안경 화면을 녹화하려면** **Record → Stop → Save** 순서로 눌러 투명 배경의 ProRes 4444 MOV를 저장합니다. 저장을 취소했다면 **Save**로 다시 열거나 **Discard**로 녹화를 버립니다.
- **테마를 바꾸려면** 오른쪽 상단에서 **Light** 또는 **Dark**를 누릅니다.

</details>

## 简体中文

1. 点击 **Project Folder**，选择 EvenHub 插件文件夹。
2. 点击 **Run**。

手机和眼镜预览会并排显示。

<details>
<summary>首次安装、录制和其他操作</summary>

### 首次安装

安装包含 npm 的 [Node.js LTS](https://nodejs.org/en/download)，然后在终端安装官方 EvenHub Simulator。

```sh
npm install -g @evenrealities/evenhub-simulator
```

如需录制视频，请使用 [Homebrew](https://brew.sh/) 安装 FFmpeg。

```sh
brew install ffmpeg
```

安装后重新打开应用。如果项目无法启动，请查看 **Development Log**，并确认所选文件夹已安装项目依赖，且能运行 `npm run dev`。

### 其他操作

- **插件已在运行？** 输入插件地址，然后点击 **Connect**。
- **切换手机预览。** 在 **Phone Preview** 中选择 **iPhone 17 Pro** 或 **Galaxy S26**。
- **操作眼镜。** 使用界面上的按钮，或点击眼镜画面后用 ↑ / ↓ 移动、Enter 单击、Shift + Enter 双击。按住 Enter，或按一下 Enter 后立即再次按住，可触发长按。
- **录制眼镜画面。** 依次点击 **Record → Stop → Save**，导出带透明背景的 ProRes 4444 MOV 文件。取消保存后，可以点击 **Save** 再次打开保存窗口，或点击 **Discard** 放弃录像。
- **切换主题。** 点击右上角的 **Light** 或 **Dark**。

</details>

## 日本語

1. **Project Folder** をクリックして、EvenHub プラグインのフォルダーを選びます。
2. **Run** をクリックします。

スマートフォンとグラスのプレビューが並んで表示されます。

<details>
<summary>初回セットアップ、録画、その他の操作</summary>

### 初回セットアップ

npm が含まれる [Node.js LTS](https://nodejs.org/en/download) をインストールしてから、ターミナルで公式の EvenHub Simulator をインストールします。

```sh
npm install -g @evenrealities/evenhub-simulator
```

録画する場合は、[Homebrew](https://brew.sh/) で FFmpeg をインストールします。

```sh
brew install ffmpeg
```

インストール後、アプリを開き直してください。プロジェクトが起動しない場合は、**Development Log** を確認し、選んだフォルダーで依存関係のインストールが済み、`npm run dev` が実行できることを確認してください。

### その他の操作

- **プラグインを起動済みの場合**は、URL を入力して **Connect** をクリックします。
- **スマートフォンのプレビューを切り替えるには、** **Phone Preview** で **iPhone 17 Pro** または **Galaxy S26** を選びます。
- **グラスを操作するには、** 画面のボタンを使うか、グラス画面をクリックしてからキーを押します。↑ / ↓ で移動、Enter でタップ、Shift + Enter でダブルタップです。Enter を長押しするか、一度押してすぐにもう一度長押しすると、長押し操作になります。
- **グラス画面を録画するには、** **Record → Stop → Save** の順にクリックし、透過背景付きの ProRes 4444 MOV ファイルを保存します。保存をキャンセルした場合は、**Save** で保存画面を開き直すか、**Discard** で録画を破棄できます。
- **テーマを切り替えるには、** 右上の **Light** または **Dark** をクリックします。

</details>

© 2026 DINKI'ssTyle
