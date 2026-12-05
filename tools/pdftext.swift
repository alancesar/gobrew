// pdftext writes the text of a PDF to a file, one "<<<PAGE n>>>" marker per
// page, using PDFKit (macOS). cmd/stylegen reads its output.
//
// Usage: swift tools/pdftext.swift <input.pdf> <output.txt>
import Foundation
import PDFKit

let args = CommandLine.arguments
guard args.count == 3 else {
    FileHandle.standardError.write("usage: pdftext <input.pdf> <output.txt>\n".data(using: .utf8)!)
    exit(2)
}
guard let doc = PDFDocument(url: URL(fileURLWithPath: args[1])) else {
    FileHandle.standardError.write("cannot open \(args[1])\n".data(using: .utf8)!)
    exit(1)
}
var out = ""
for i in 0..<doc.pageCount {
    out += "\n<<<PAGE \(i + 1)>>>\n" + (doc.page(at: i)?.string ?? "")
}
do {
    try out.write(toFile: args[2], atomically: true, encoding: .utf8)
} catch {
    FileHandle.standardError.write("cannot write \(args[2]): \(error)\n".data(using: .utf8)!)
    exit(1)
}
