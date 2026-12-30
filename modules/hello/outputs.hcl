# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

output "path" {
  description = "Path of the file."
  value       = file.hello.path
}
