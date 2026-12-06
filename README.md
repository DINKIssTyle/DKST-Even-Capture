# DKST Even Capture

[English](#english) · [한국어](#한국어) · [简体中文](#简体中文) · [日本語](#日本語)

## English

DKST Even Capture is a macOS app for previewing an EvenHub plugin on a phone and glasses side by side. Use it to try the plugin’s settings, control the glasses, and record the glasses display with a transparent background.

### Install and open

1. Install [Node.js LTS for macOS](https://nodejs.org/en/download), which includes npm.
2. Install the official EvenHub Simulator in Terminal.

   ```sh
   npm install -g @evenrealities/evenhub-simulator
   ```

3. To record video, install FFmpeg. If you use [Homebrew](https://brew.sh/), run this in Terminal.

   ```sh
   brew install ffmpeg
   ```

4. Open **DKST Even Capture.app**. If the app was already open while you installed the tools, quit and reopen it.

### Open a plugin

- **Connect to a URL.** Enter the plugin’s web app URL, such as `http://localhost:5173`, then click **Connect**.
- **Run a local project.** Click **Project Folder**, choose the folder containing the plugin’s `package.json`, then click **Run**. Install the project’s dependencies first and make sure it defines an `npm run dev` command. If the URL is not detected, check **Development Log** at the bottom and enter the address manually.
- When **Connected** appears, use the **Phone Preview** menu to choose **iPhone 17 Pro** or **Galaxy S26**. You can click, type, and scroll in the phone preview. The simulator runs in the background and its windows usually hide after connecting.

### Control the glasses

Use the buttons under **Glasses Preview**, or click the glasses display to use the keyboard.

| Key | Action |
| --- | --- |
| ↑ / ↓ | Move up or down |
| Enter | Tap |
| Enter twice quickly or Shift + Enter | Double-tap |
| Hold Enter | Long-press |
| Tap Enter, then quickly press and hold it | Tap, then long-press |

### Record and save

1. Click **Record** and interact with the plugin.
2. Click **Stop**, choose a filename and location, then click **Save**.
3. If you cancel the save dialog, click **Save** to reopen it or **Discard** to delete the unsaved recording.

The saved ProRes 4444 MOV contains the glasses display with transparency.

Use **Light** or **Dark** in the upper-right corner to switch themes. The app remembers your choice.

## 한국어

DKST Even Capture는 macOS에서 EvenHub 플러그인의 휴대폰과 안경 화면을 나란히 보여주는 앱입니다. 휴대폰에서 플러그인 설정을 조작하고 안경 입력을 테스트하거나, 안경 화면을 투명 배경으로 녹화할 수 있습니다.

### 설치 및 실행

1. npm이 포함된 [macOS용 Node.js LTS](https://nodejs.org/en/download)를 설치합니다.
2. 터미널에서 공식 EvenHub Simulator를 설치합니다.

   ```sh
   npm install -g @evenrealities/evenhub-simulator
   ```

3. 영상을 녹화하려면 FFmpeg가 필요합니다. [Homebrew](https://brew.sh/)를 사용한다면 터미널에서 다음 명령을 실행합니다.

   ```sh
   brew install ffmpeg
   ```

4. **DKST Even Capture.app**을 엽니다. 도구를 설치할 때 앱이 열려 있었다면 종료한 뒤 다시 실행합니다.

### 플러그인 열기

- **URL로 연결합니다.** `http://localhost:5173`과 같은 플러그인 웹앱 주소를 입력하고 **Connect**를 누릅니다.
- **로컬 프로젝트를 실행합니다.** **Project Folder**를 눌러 플러그인의 `package.json`이 있는 폴더를 선택한 뒤 **Run**을 누릅니다. 프로젝트의 의존성이 설치되어 있고 `npm run dev`로 실행할 수 있어야 합니다. 주소를 자동으로 찾지 못하면 하단의 **Development Log**를 확인하고 직접 입력합니다.
- **Connected**가 표시되면 **Phone Preview**의 메뉴에서 **iPhone 17 Pro** 또는 **Galaxy S26**을 선택합니다. 폰 화면에서 클릭, 입력, 스크롤을 할 수 있습니다. 시뮬레이터는 백그라운드에서 실행되며 보통 연결 후 창이 숨겨집니다.

### 안경 조작

**Glasses Preview** 아래 버튼을 사용하거나, 안경 화면을 클릭한 뒤 키보드로 조작합니다.

| 키 | 동작 |
| --- | --- |
| ↑ / ↓ | 위아래 이동 |
| Enter | 탭 |
| Enter 빠르게 두 번 또는 Shift + Enter | 더블 탭 |
| Enter 길게 누르기 | 롱탭 |
| Enter를 짧게 누른 직후 다시 길게 누르기 | 탭 후 롱탭 |

### 녹화 및 저장

1. **Record**를 누르고 플러그인을 조작합니다.
2. **Stop**을 누르고 파일 이름과 저장 위치를 정한 뒤 **Save**를 누릅니다.
3. 저장 창을 닫았다면 **Save**로 다시 열거나 **Discard**로 저장하지 않은 녹화를 버립니다.

안경 화면은 투명 배경을 포함한 ProRes 4444 MOV로 저장됩니다.

오른쪽 상단의 **Light** 또는 **Dark**로 테마를 바꿀 수 있습니다. 선택한 테마는 다음 실행 때도 적용됩니다.

## 简体中文

DKST Even Capture 是一款 macOS 应用，可并排预览 EvenHub 插件的手机界面和眼镜画面。你可以在手机预览中调整插件设置、测试眼镜操作，并录制带透明背景的眼镜画面。

### 安装和启动

1. 安装 [macOS 版 Node.js LTS](https://nodejs.org/en/download)，其中包含 npm。
2. 在终端安装官方 EvenHub Simulator。

   ```sh
   npm install -g @evenrealities/evenhub-simulator
   ```

3. 录制视频需要 FFmpeg。如果使用 [Homebrew](https://brew.sh/)，请在终端执行以下命令。

   ```sh
   brew install ffmpeg
   ```

4. 打开 **DKST Even Capture.app**。如果安装工具时应用已经打开，请退出后重新打开。

### 打开插件

- **通过 URL 连接。** 输入插件的网页地址，例如 `http://localhost:5173`，然后点击 **Connect**。
- **运行本地项目。** 点击 **Project Folder**，选择包含插件 `package.json` 的文件夹，再点击 **Run**。请先安装项目依赖，并确认项目可以通过 `npm run dev` 启动。如果未能自动识别地址，请查看底部的 **Development Log**，然后手动输入地址。
- 显示 **Connected** 后，可在 **Phone Preview** 菜单中选择 **iPhone 17 Pro** 或 **Galaxy S26**。你可以在手机预览中点击、输入和滚动。模拟器在后台运行，连接后通常会自动隐藏窗口。

### 操作眼镜

使用 **Glasses Preview** 下方的按钮，或点击眼镜画面后使用键盘操作。

| 按键 | 操作 |
| --- | --- |
| ↑ / ↓ | 向上或向下移动 |
| Enter | 单击 |
| 快速按两次 Enter 或按 Shift + Enter | 双击 |
| 按住 Enter | 长按 |
| 按一下 Enter，随即再次按住 | 单击后长按 |

### 录制与保存

1. 点击 **Record**，然后操作插件。
2. 点击 **Stop**，选择文件名和保存位置，然后点击 **Save**。
3. 如果取消了保存，可以点击 **Save** 重新打开保存窗口，或点击 **Discard** 放弃未保存的录像。

眼镜画面将保存为带透明背景的 ProRes 4444 MOV 文件。

点击右上角的 **Light** 或 **Dark** 可切换主题。应用会记住你的选择。

## 日本語

DKST Even Capture は、EvenHub プラグインのスマートフォン画面とグラス画面を並べて確認できる macOS アプリです。スマートフォンのプレビューからプラグインを設定し、グラスの操作を試したり、グラス画面を透過背景付きで録画したりできます。

### インストールと起動

1. npm が含まれる [macOS 用 Node.js LTS](https://nodejs.org/en/download) をインストールします。
2. ターミナルで公式の EvenHub Simulator をインストールします。

   ```sh
   npm install -g @evenrealities/evenhub-simulator
   ```

3. 動画の録画には FFmpeg が必要です。[Homebrew](https://brew.sh/) を使う場合は、ターミナルで次のコマンドを実行します。

   ```sh
   brew install ffmpeg
   ```

4. **DKST Even Capture.app** を開きます。ツールのインストール時にアプリを開いていた場合は、終了してから開き直してください。

### プラグインを開く

- **URL で接続する。** `http://localhost:5173` など、プラグインの Web アプリの URL を入力して **Connect** をクリックします。
- **ローカルのプロジェクトを実行する。** **Project Folder** をクリックしてプラグインの `package.json` があるフォルダーを選び、**Run** をクリックします。あらかじめプロジェクトの依存関係をインストールし、`npm run dev` で起動できることを確認してください。URL が自動で見つからない場合は、画面下部の **Development Log** を確認し、URL を手入力します。
- **Connected** と表示されたら、**Phone Preview** のメニューで **iPhone 17 Pro** または **Galaxy S26** を選べます。スマートフォンのプレビュー内でクリック、文字入力、スクロールができます。シミュレーターはバックグラウンドで動作し、通常は接続後にウインドウが非表示になります。

### グラスを操作する

**Glasses Preview** の下にあるボタンを使うか、グラス画面をクリックしてキーボードで操作します。

| キー | 操作 |
| --- | --- |
| ↑ / ↓ | 上下に移動 |
| Enter | タップ |
| Enter を素早く 2 回、または Shift + Enter | ダブルタップ |
| Enter を長押し | 長押し |
| Enter を短く押した直後に、もう一度押し続ける | タップしてから長押し |

### 録画と保存

1. **Record** をクリックしてプラグインを操作します。
2. **Stop** をクリックし、ファイル名と保存先を選んで **Save** をクリックします。
3. 保存をキャンセルした場合は、**Save** で保存画面を開き直すか、**Discard** で未保存の録画を破棄できます。

グラス画面は透過背景付きの ProRes 4444 MOV ファイルとして保存されます。

右上の **Light** または **Dark** でテーマを切り替えられます。選択したテーマは次回の起動時にも適用されます。

© 2026 DINKI'ssTyle
