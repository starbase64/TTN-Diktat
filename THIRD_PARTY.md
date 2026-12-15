# Sources and licenses / Quellen und Lizenzen

TTN Diktat is independently maintained by starbase64. The [MIT license](LICENSE) covers the original TTN code. Third-party components retain their own licenses, copyright and trademark notices. No endorsement by any upstream project is implied.

| Component | Purpose | Notices |
| --- | --- | --- |
| [Handy v0.10.3](https://github.com/cjpais/Handy/tree/v0.10.3) by CJ Pais | Modified engine and configuration UI. Changes in [localize.py](localize.py) | [MIT](Handy-LICENSE.txt) |
| [Go](https://go.dev/) | Launcher and installer | [BSD](GO-LICENSE.txt) |
| [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) and [ggml](https://github.com/ggml-org/ggml) | Local speech runtime | [MIT](licenses/transcribe.cpp.txt), [ggml MIT](licenses/ggml.txt) |
| [Silero VAD](https://github.com/snakers4/silero-vad) | Voice activity detection | [MIT](licenses/Silero.txt) |
| [React](https://github.com/facebook/react), [Lucide](https://lucide.dev/) and [Tauri](https://github.com/tauri-apps/tauri) | UI | [React](licenses/React.txt), [Lucide](licenses/Lucide.txt), [Tauri](licenses/Tauri.txt) |
| [Whisper](https://github.com/openai/whisper) | German speech recognition | [MIT](licenses/Whisper.txt) |
| [llama.cpp b13304](https://github.com/ggml-org/llama.cpp/releases/tag/b13304) | Local inference with Vulkan, Metal or CPU | [MIT](licenses/llama.cpp.txt), [LLVM OpenMP](LICENSE-LLVM-OpenMP) |
| [Qwen2.5 7B Instruct GGUF](https://huggingface.co/bartowski/Qwen2.5-7B-Instruct-GGUF) | Editing and translation | [Apache 2.0](licenses/Apache-2.0.txt) |

The Windows setup retrieves the upstream Handy MSI for runtime files, llama.cpp and the two large model files separately. The [Handy Rust dependencies](https://github.com/cjpais/Handy/blob/v0.10.3/src-tauri/Cargo.lock) and [frontend dependencies](https://github.com/cjpais/Handy/blob/v0.10.3/bun.lock) are pinned by the upstream project. The upstream donation link remains available in About.
