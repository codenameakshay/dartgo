import 'dart:io';
extension type MyFile(File file) {
  void exists() {}
}
void f(MyFile file) async {
  file.exists();
}
