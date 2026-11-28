f() {
  print(() {});
  print(
    () =>
        () => 0,
  );
}
