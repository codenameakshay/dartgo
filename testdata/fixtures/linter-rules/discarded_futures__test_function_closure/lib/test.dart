void f() {
  () {
    createDir('.');
  }();
}

Future<void> createDir(String path) async {}
