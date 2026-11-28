int test<T extends int Function(int)>(T Function() createT) {
  return createT()('');
}
