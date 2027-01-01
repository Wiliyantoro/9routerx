class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/yanstd888/9routerx"
  version "1.14.0"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.14.0/9routerx-darwin-amd64"
      sha256 "9fe9c81f05d97c7dd0b9f24e3dfc4070b504ad456055c7a00b6888572a5b3f67"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.14.0/9routerx-darwin-arm64"
      sha256 "5b22edb01d9ecff29987bda16047f9e86368ee69e3a5efe75db4e3e152f98ce1"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.14.0/9routerx-linux-amd64"
      sha256 "849b55228e797917331794626961a6404ff03cd36d2430f1e9c95345b7ae0144"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.14.0/9routerx-linux-arm64"
      sha256 "925110027b054f59c5d9dce172695cdbafeebbc1ca9f93c2cd35c8184dac5cb9"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
