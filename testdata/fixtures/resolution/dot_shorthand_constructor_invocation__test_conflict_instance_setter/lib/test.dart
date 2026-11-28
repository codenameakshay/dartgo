class A {
  int? val;
  A.value(this.val);

  // Same name as constructor
  set value(int v) {
    val = v;
  }
}

void main() {
  A _ = .value(1);
}
