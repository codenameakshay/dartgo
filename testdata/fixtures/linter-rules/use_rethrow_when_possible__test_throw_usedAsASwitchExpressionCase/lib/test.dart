void f() {
  try {} catch (e) {
    var x = switch(e) {
      'a' => 1,
      'b' => 2,
      _ => throw e,
    };
  }
}
