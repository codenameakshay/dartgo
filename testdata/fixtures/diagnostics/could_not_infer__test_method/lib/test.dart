class C {
  T f<T>(T t) => null;
}
main() { new C().f(<S>(S s) => s); }
