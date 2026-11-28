import 'dart:io';
void f(String path) async {
  await FileSystemEntity.isDirectory(path);
}
