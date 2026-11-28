void f() {
  try {} catch (e) {
    [if (true) throw e];
  }
}

void g({int? p}) {}
