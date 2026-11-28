import 'dart:io';
void f(String path) async {
  FileSystemEntity.isDirectorySync(path);
}
