Map<T, U> foo<T extends num, U>() => throw Error();

main() {
  foo<int>();
}
