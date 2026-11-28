class C {
  C.named();
  C call() => this;
}

void main() {
  final C _ = .named()();
}
