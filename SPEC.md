# api-tutor

**Language:** Go
**Source:** https://arxiv.org/abs/2603.15159
**Estimated lines:** 5500

## Problem

Enterprise developers cannot effectively use AI coding assistants (Copilot, Claude, etc.) with their internal/private libraries because LLMs have never seen those APIs, and simply injecting docs into context (RAG) is insufficient — models still misuse calling conventions, miss required parameters, and hallucinate nonexistent methods.

## Solution

api-tutor is a CLI tool and optional API service that ingests a company's private library source code and documentation, then uses PriCoder-inspired graph-based synthetic data generation to produce high-quality training examples. It outputs either LoRA fine-tuning datasets (for local models via Ollama/llama.cpp), optimized few-shot context packs for hosted LLMs, or both. A single `api-tutor learn ./my-sdk` command analyzes the library, builds a progressive API usage graph, synthesizes diverse code examples through graph evolution, prunes low-quality samples, and ships a ready-to-use adapter or context bundle.

## Expected Files

["main.go","cmd/root.go","cmd/learn.go","cmd/serve.go","cmd/export.go","cmd/validate.go","internal/parser/parser.go","internal/parser/golang.go","internal/parser/python.go","internal/parser/typescript.go","internal/parser/types.go","internal/graph/graph.go","internal/graph/evolution.go","internal/graph/pruning.go","internal/graph/node.go","internal/synth/synthesizer.go","internal/synth/prompt_templates.go","internal/synth/diversity.go","internal/synth/quality.go","internal/export/lora_dataset.go","internal/export/context_pack.go","internal/export/ollama.go","internal/llm/client.go","internal/llm/ollama.go","internal/llm/openai.go","internal/llm/anthropic.go","internal/docs/extractor.go","internal/docs/markdown.go","internal/docs/docstring.go","internal/server/server.go","internal/server/handlers.go","internal/config/config.go","internal/store/store.go","internal/store/sqlite.go","go.mod","go.sum","Dockerfile","Makefile"]
