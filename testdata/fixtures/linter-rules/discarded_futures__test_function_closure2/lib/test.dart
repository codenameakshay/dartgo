Future<void> f() async {
  () {
    createDir('.');
  }();
}

Future<void> createDir(String path) async {}
