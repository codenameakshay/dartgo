class C {
  const C();
  T call<T>(T value) => value;
}
const f = C()<int>;
