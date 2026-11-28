import 'dart:io';
extension type MyDir(Directory dir) implements Directory {}
void f(MyDir dir) async {
  await dir.exists();
}
