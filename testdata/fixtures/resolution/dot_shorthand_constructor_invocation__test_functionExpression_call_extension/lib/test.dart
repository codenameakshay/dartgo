class C {}

extension CallC on C {
  C call() => this;
}

void main() {
  final C _ = .new()();
}
