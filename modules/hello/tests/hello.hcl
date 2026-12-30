# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

host "web" {
  address = "192.0.2.10"
}

variables {
  host = host.web
}

run "default" {
  assert {
    condition = file.hello.content == "Hello world\n"
  }
  assert {
    condition = output.path == "/etc/hello"
  }
}

# Only applied on the machine that --machine names.
run "applied" {
  apply = true
  variables {
    name = "tofu-demo"
    path = "/etc/hello-tofu-demo"
  }
  assert {
    condition = output.path == "/etc/hello-tofu-demo"
  }
}

run "wrong_name" {
  variables {
    name = ["a", "b"]
  }
  expect_error = "string required"
}
