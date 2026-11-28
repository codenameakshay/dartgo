class C {
  C call<T>(T t) => this;
}

void main() {
  C _ = .new()<int>(0);
}
