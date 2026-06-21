import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:frontend/services/api_client.dart';
import 'package:frontend/services/download_helper.dart';
import 'package:go_router/go_router.dart';

class EditorScreen extends ConsumerStatefulWidget {
  final String paperId;
  const EditorScreen({super.key, required this.paperId});

  @override
  ConsumerState<EditorScreen> createState() => _EditorScreenState();
}

class _EditorScreenState extends ConsumerState<EditorScreen> {
  List<dynamic> questions = [];
  bool isLoading = true;
  String? _activeExportLabel;

  @override
  void initState() {
    super.initState();
    _fetchQuestions();
  }

  Future<void> _fetchQuestions() async {
    try {
      final api = ref.read(apiClientProvider);
      if (!await api.hasToken()) {
        if (mounted) context.go('/login');
        return;
      }
      final res = await api.get('questions/paper/${widget.paperId}');
      if (!mounted) return;
      setState(() {
        questions = res.data ?? [];
        for (var q in questions) {
          q['selected'] = false;
        }
        isLoading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => isLoading = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text("Failed to load questions: $e")));
    }
  }

  Future<void> _showPasswordDialog() async {
    final controller = TextEditingController();
    await showDialog(
      context: context,
      builder: (context) {
        return AlertDialog(
          title: const Text("PDF Password"),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Text(
                "Set the teacher password required to open and print the exported PDF. "
                "Leave blank to remove protection. The principal (admin) always has full access.",
                style: TextStyle(fontSize: 13),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: controller,
                obscureText: true,
                decoration: const InputDecoration(
                  labelText: "Teacher PDF password",
                  prefixIcon: Icon(Icons.lock_outline),
                  border: OutlineInputBorder(),
                ),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text("Cancel"),
            ),
            FilledButton(
              onPressed: () async {
                try {
                  await ref.read(apiClientProvider).put(
                    'papers/${widget.paperId}',
                    data: {"pdf_password": controller.text.trim()},
                  );
                  if (!context.mounted) return;
                  Navigator.pop(context);
                  if (mounted) {
                    ScaffoldMessenger.of(context).showSnackBar(
                      const SnackBar(content: Text("PDF password updated")),
                    );
                  }
                } catch (e) {
                  if (context.mounted) {
                    ScaffoldMessenger.of(context).showSnackBar(
                      SnackBar(content: Text("Could not update password: $e")),
                    );
                  }
                }
              },
              child: const Text("Save"),
            ),
          ],
        );
      },
    );
  }

  Future<void> _deleteSelected() async {
    final selected = questions.where((q) => q['selected'] == true).toList();
    if (selected.isEmpty) return;
    try {
      final api = ref.read(apiClientProvider);
      for (final q in selected) {
        await api.delete('questions/${q['id']}');
      }
      if (!mounted) return;
      setState(() => questions.removeWhere((q) => q['selected'] == true));
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text("Selected questions deleted")),
      );
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text("Delete failed: $e")));
      }
    }
  }

  Future<void> _downloadExport(
    String path,
    String filename,
    String contentType,
    String label,
  ) async {
    if (_activeExportLabel != null) return;
    setState(() => _activeExportLabel = label);
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(
        SnackBar(
          content: Text("Preparing $label. This may take a few seconds."),
          duration: const Duration(seconds: 6),
        ),
      );

    try {
      final res = await ref.read(apiClientProvider).download(path);
      final bytes = Uint8List.fromList(res.data ?? const []);
      downloadBytes(bytes, filename, contentType);
      if (!mounted) return;
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(
            content: Text("Download started: $filename"),
            backgroundColor: Colors.green.shade700,
          ),
        );
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text("Export failed: $e")));
      }
    } finally {
      if (mounted) {
        setState(() => _activeExportLabel = null);
      }
    }
  }

  Future<void> _showEditDialog(int index) async {
    final q = questions[index];
    final questionController = TextEditingController(
      text: q['content_rich_text']?.toString() ?? '',
    );
    final answerController = TextEditingController(
      text: q['answer_rich_text']?.toString() ?? '',
    );
    final marksController = TextEditingController(
      text: q['marks']?.toString() ?? '1',
    );
    final typeController = TextEditingController(
      text: q['type']?.toString() ?? '',
    );
    final bloomController = TextEditingController(
      text: q['bloom_level']?.toString() ?? '',
    );
    final difficultyController = TextEditingController(
      text: q['difficulty']?.toString() ?? '',
    );
    final obeController = TextEditingController(
      text: q['obe_mapping']?.toString() ?? '',
    );

    await showDialog(
      context: context,
      builder: (context) {
        return AlertDialog(
          title: const Text("Edit Question"),
          content: SizedBox(
            width: 560,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: questionController,
                    maxLines: 4,
                    decoration: const InputDecoration(
                      labelText: "Question",
                      border: OutlineInputBorder(),
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: answerController,
                    maxLines: 4,
                    decoration: const InputDecoration(
                      labelText: "Answer",
                      border: OutlineInputBorder(),
                    ),
                  ),
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          controller: marksController,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(
                            labelText: "Marks",
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: TextField(
                          controller: typeController,
                          decoration: const InputDecoration(
                            labelText: "Type",
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          controller: bloomController,
                          decoration: const InputDecoration(
                            labelText: "Bloom",
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: TextField(
                          controller: difficultyController,
                          decoration: const InputDecoration(
                            labelText: "Difficulty",
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: obeController,
                    decoration: const InputDecoration(
                      labelText: "OBE Mapping",
                      border: OutlineInputBorder(),
                    ),
                  ),
                ],
              ),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text("Cancel"),
            ),
            FilledButton(
              onPressed: () async {
                final payload = {
                  "content_rich_text": questionController.text.trim(),
                  "answer_rich_text": answerController.text.trim(),
                  "marks": int.tryParse(marksController.text.trim()) ?? 1,
                  "type": typeController.text.trim(),
                  "bloom_level": bloomController.text.trim(),
                  "difficulty": difficultyController.text.trim(),
                  "obe_mapping": obeController.text.trim(),
                };
                final res = await ref
                    .read(apiClientProvider)
                    .put('questions/${q['id']}', data: payload);
                if (!mounted) return;
                setState(() {
                  questions[index] = {
                    ...res.data,
                    'selected': q['selected'] ?? false,
                  };
                });
                if (!context.mounted) return;
                Navigator.pop(context);
              },
              child: const Text("Save"),
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Review & Edit Questions'),
        actions: [
          IconButton(
            onPressed: _showPasswordDialog,
            icon: const Icon(Icons.lock_outline),
            tooltip: "Set PDF password",
          ),
          const SizedBox(width: 4),
          TextButton.icon(
            onPressed: _activeExportLabel == null ? _showExportDialog : null,
            icon: _activeExportLabel == null
                ? const Icon(Icons.download, color: Colors.white)
                : const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: Colors.white,
                    ),
                  ),
            label: Text(
              _activeExportLabel == null ? "Export" : "Preparing...",
              style: const TextStyle(color: Colors.white),
            ),
            style: TextButton.styleFrom(backgroundColor: Colors.green.shade700),
          ),
          const SizedBox(width: 16),
        ],
      ),
      body: isLoading
          ? const Center(child: CircularProgressIndicator())
          : questions.isEmpty
          ? const Center(
              child: Text(
                "No questions generated. Try uploading a different syllabus.",
              ),
            )
          : LayoutBuilder(
              builder: (context, constraints) {
                final isWide = constraints.maxWidth >= 980;
                final list = _buildQuestionList();
                if (!isWide) {
                  return list;
                }
                return Row(
                  children: [
                    SizedBox(width: 260, child: _buildActionRail()),
                    Expanded(child: list),
                  ],
                );
              },
            ),
    );
  }

  Widget _buildActionRail() {
    final selectedCount = questions.where((q) => q['selected'] == true).length;
    return Container(
      color: Theme.of(context).colorScheme.surfaceContainerHighest,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const Text(
            "Actions",
            style: TextStyle(fontWeight: FontWeight.bold, fontSize: 18),
          ),
          const SizedBox(height: 16),
          FilledButton.icon(
            onPressed: () => context.go('/generate'),
            icon: const Icon(Icons.add),
            label: const Text("New Paper"),
          ),
          const SizedBox(height: 8),
          OutlinedButton.icon(
            onPressed: selectedCount == 0 ? null : _deleteSelected,
            icon: const Icon(Icons.delete_outline),
            label: Text("Delete Selected ($selectedCount)"),
            style: OutlinedButton.styleFrom(foregroundColor: Colors.red),
          ),
        ],
      ),
    );
  }

  Widget _buildQuestionList() {
    return ListView.builder(
      padding: const EdgeInsets.all(24),
      itemCount: questions.length,
      itemBuilder: (context, index) {
        final q = questions[index];
        return Card(
          margin: const EdgeInsets.only(bottom: 16),
          elevation: 1,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Checkbox(
                      value: q['selected'] ?? false,
                      onChanged: (val) => setState(() => q['selected'] = val),
                    ),
                    Text(
                      "Q${index + 1}. [${q['marks']} Marks]",
                      style: const TextStyle(fontWeight: FontWeight.bold),
                    ),
                    const Spacer(),
                    Chip(
                      label: Text(q['bloom_level'] ?? 'N/A'),
                      side: BorderSide.none,
                    ),
                    const SizedBox(width: 8),
                    Chip(
                      label: Text(q['obe_mapping'] ?? 'CO1'),
                      side: BorderSide.none,
                    ),
                    IconButton(
                      icon: const Icon(Icons.edit_outlined),
                      tooltip: "Edit question",
                      onPressed: () => _showEditDialog(index),
                    ),
                  ],
                ),
                Container(
                  width: double.infinity,
                  margin: const EdgeInsets.only(top: 8, left: 48),
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    border: Border.all(
                      color: Theme.of(context).colorScheme.outlineVariant,
                    ),
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        "Question",
                        style: TextStyle(
                          color: Theme.of(context).colorScheme.onSurfaceVariant,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      if (q['image_base64'] != null &&
                          q['image_base64'].toString().isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.symmetric(vertical: 12),
                          child: Image.memory(
                            base64Decode(q['image_base64']),
                            height: 150,
                          ),
                        ),
                      Text(
                        (q['content_rich_text'] ?? '').replaceAll(
                          RegExp(r'<[^>]*>'),
                          '',
                        ),
                        style: const TextStyle(fontSize: 16),
                      ),
                      const Divider(height: 32),
                      const Text(
                        "Answer Key",
                        style: TextStyle(
                          color: Colors.green,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      Text(
                        (q['answer_rich_text'] ?? '').replaceAll(
                          RegExp(r'<[^>]*>'),
                          '',
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  void _showExportDialog() {
    showDialog(
      context: context,
      builder: (context) {
        return AlertDialog(
          title: const Text("Export Options"),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Padding(
                padding: EdgeInsets.only(bottom: 8),
                child: Text(
                  "If a PDF password is set, exported PDFs are AES-256 encrypted. "
                  "Teachers open with the paper password; the principal has full access.",
                  style: TextStyle(fontSize: 12, color: Colors.grey),
                ),
              ),
              ListTile(
                leading: const Icon(Icons.picture_as_pdf, color: Colors.red),
                title: const Text("Question Paper PDF"),
                subtitle: const Text("Printable paper without answers"),
                onTap: () {
                  Navigator.pop(context);
                  _downloadExport(
                    'export/pdf/${widget.paperId}',
                    'question_paper_${widget.paperId}.pdf',
                    'application/pdf',
                    'question paper PDF',
                  );
                },
              ),
              ListTile(
                leading: const Icon(Icons.key, color: Colors.blue),
                title: const Text("Answer Key PDF"),
                subtitle: const Text("Answers in a separate document"),
                onTap: () {
                  Navigator.pop(context);
                  _downloadExport(
                    'export/pdf/${widget.paperId}?mode=answer_key',
                    'answer_key_${widget.paperId}.pdf',
                    'application/pdf',
                    'answer key PDF',
                  );
                },
              ),
              ListTile(
                leading: const Icon(Icons.table_chart, color: Colors.green),
                title: const Text("Question Bank Excel"),
                subtitle: const Text("Spreadsheet for archive or review"),
                onTap: () {
                  Navigator.pop(context);
                  _downloadExport(
                    'export/excel/${widget.paperId}',
                    'question_bank_${widget.paperId}.xlsx',
                    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
                    'question bank Excel',
                  );
                },
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text("Cancel"),
            ),
          ],
        );
      },
    );
  }
}
