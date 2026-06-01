
import os
import fnmatch


def should_ignore(path, ignore_patterns):
    """检查是否应该忽略该路径"""
    path_components = path.replace(os.sep, '/').split('/')
    
    for component in path_components:
        for pattern in ignore_patterns:
            if fnmatch.fnmatch(component, pattern):
                return True
    
    for pattern in ignore_patterns:
        if fnmatch.fnmatch(path, pattern) or fnmatch.fnmatch(os.path.basename(path), pattern):
            return True
    
    return False


def is_code_file(filename):
    """判断是否为代码文件"""
    code_extensions = {
        '.go', '.js', '.jsx', '.ts', '.tsx', '.vue', '.html', '.css', '.scss', '.less',
        '.json', '.yaml', '.yml', '.xml', '.md', '.txt', '.sh', '.bat', '.ps1',
        '.py', '.java', '.c', '.cpp', '.h', '.hpp', '.cs', '.php', '.rb', '.swift',
        '.kt', '.rs', '.sql', '.conf', '.ini', '.cfg'
    }
    _, ext = os.path.splitext(filename.lower())
    return ext in code_extensions


def export_code_to_txt(root_dir, output_file, ignore_patterns=None):
    """
    导出代码到txt文件
    
    Args:
        root_dir: 要扫描的根目录
        output_file: 输出文件路径
        ignore_patterns: 要忽略的目录/文件模式列表
    """
    if ignore_patterns is None:
        ignore_patterns = [
            '.git', '.idea', '.vscode', '__pycache__', 'node_modules', 'vendor',
            'dist', 'build', '.next', '.nuxt', 'coverage', '.DS_Store',
            '*.exe', '*.dll', '*.so', '*.dylib', '*.bin', '*.obj', '*.o',
            '*.a', '*.lib', '*.pyc', '*.pyo', '*.class',
            '*.png', '*.jpg', '*.jpeg', '*.gif', '*.bmp', '*.ico', '*.svg',
            '*.zip', '*.tar', '*.gz', '*.rar', '*.7z',
            '*.log', '*.tmp', '*.swp', '*.swo', '*~',
            'assets', 'docs', '.trae', '.claude', '.codex', '.cursor', '.aone_copilot'
        ]
    
    with open(output_file, 'w', encoding='utf-8') as out_f:
        out_f.write(f"=== Code Export ===\n")
        out_f.write(f"Project: {os.path.basename(root_dir)}\n")
        out_f.write(f"Root Directory: {root_dir}\n\n")
        
        file_count = 0
        total_size = 0
        
        for dirpath, dirnames, filenames in os.walk(root_dir):
            # 过滤要忽略的目录
            dirnames[:] = [d for d in dirnames if not should_ignore(d, ignore_patterns)]
            
            for filename in filenames:
                filepath = os.path.join(dirpath, filename)
                rel_path = os.path.relpath(filepath, root_dir)
                
                # 检查是否忽略
                if should_ignore(rel_path, ignore_patterns):
                    continue
                
                # 检查是否为代码文件
                if not is_code_file(filename):
                    continue
                
                try:
                    file_size = os.path.getsize(filepath)
                    with open(filepath, 'r', encoding='utf-8') as f:
                        content = f.read()
                    
                    out_f.write(f"{'='*80}\n")
                    out_f.write(f"FILE: {rel_path}\n")
                    out_f.write(f"{'='*80}\n")
                    out_f.write(content)
                    out_f.write(f"\n\n")
                    
                    file_count += 1
                    total_size += file_size
                    print(f"Exported: {rel_path}")
                    
                except Exception as e:
                    print(f"Error reading {rel_path}: {e}")
        
        out_f.write(f"\n{'='*80}\n")
        out_f.write(f"=== Summary ===\n")
        out_f.write(f"Total files exported: {file_count}\n")
        out_f.write(f"Total size: {total_size / 1024:.2f} KB\n")
        
        print(f"\nExport complete!")
        print(f"Total files exported: {file_count}")
        print(f"Total size: {total_size / 1024:.2f} KB")
        print(f"Output file: {output_file}")


if __name__ == "__main__":
    script_dir = os.path.dirname(os.path.abspath(__file__))
    output_path = os.path.join(script_dir, "project_code_export.txt")
    export_code_to_txt(script_dir, output_path)

