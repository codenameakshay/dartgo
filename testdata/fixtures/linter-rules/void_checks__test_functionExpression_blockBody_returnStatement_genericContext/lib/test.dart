generics_with_function() {
  g<T>(T Function() p) => p();
  g(() {
    return 1;
  });
}
