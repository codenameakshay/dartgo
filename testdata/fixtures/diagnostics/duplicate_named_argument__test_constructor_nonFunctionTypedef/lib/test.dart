class C {
  C({int? a, int? b});
}
typedef D = C;
main() {
  D(a: 1, a: 2);
}
