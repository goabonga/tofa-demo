# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

variable "host" {
  description = "Machine that has the file."
  type        = host
}

variable "name" {
  description = "Whom the file says hello to."
  type        = string
  default     = "world"
}

variable "path" {
  description = "Path of the file."
  type        = string
  default     = "/etc/hello"
}
