void foo() {
  var buffer = '';
  for (int i = 0; i < 10; i++) {
    buffer = '${buffer + 'a'}a';
  }
}
