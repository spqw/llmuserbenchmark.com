class LlmBench < Formula
  desc "Benchmark local LLM runtimes and submit optional leaderboard results"
  homepage "https://llmuserbenchmark.com"
  version "0.1.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/spqw/llmuserbenchmark.com/releases/download/v#{version}/llm-bench-darwin-arm64"
      sha256 "REPLACE_WITH_ARM64_SHA256"
    else
      url "https://github.com/spqw/llmuserbenchmark.com/releases/download/v#{version}/llm-bench-darwin-amd64"
      sha256 "REPLACE_WITH_AMD64_SHA256"
    end
  end

  def install
    bin.install Dir["llm-bench-darwin-*"][0] => "llm-bench"
  end

  test do
    assert_match "llm-bench", shell_output("#{bin}/llm-bench --version")
  end
end
