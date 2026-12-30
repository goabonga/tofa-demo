# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

# A file that says hello, on one machine.

resource "file" "hello" {
  host       = var.host
  privileged = true
  path       = var.path
  content    = "Hello ${var.name}\n"
}
