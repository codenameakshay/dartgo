import 'dart:io';
extension type MyFile(File file) implements File {}
void f(MyFile file) async {
  await file.exists();
}
