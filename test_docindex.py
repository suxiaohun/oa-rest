#!/usr/bin/env python3
"""
文档索引接口测试脚本
"""
import requests
import json
import sys

def test_upload_document(api_base_url="http://localhost:8080/api", auth_token=None):
    """测试上传文档到索引服务"""
    
    # 测试文件路径
    test_file = "test.txt"
    
    # 创建测试文件
    with open(test_file, "w", encoding="utf-8") as f:
        f.write("这是一个测试文档，用于测试文档索引功能。\n")
        f.write("文档索引服务可以将文档上传到FAISS向量数据库中。\n")
    
    url = f"{api_base_url}/docindex/upload"
    
    # 准备请求头
    headers = {}
    if auth_token:
        headers["Authorization"] = f"Bearer {auth_token}"
    
    # 准备文件
    files = {
        'file': ('test.txt', open(test_file, 'rb'), 'text/plain')
    }
    
    try:
        print(f"正在测试文档索引上传接口: {url}")
        print(f"认证头: {headers}")
        
        response = requests.post(url, headers=headers, files=files)
        
        print(f"状态码: {response.status_code}")
        print(f"响应头: {dict(response.headers)}")
        print(f"响应内容: {response.text}")
        
        if response.status_code == 200:
            try:
                result = response.json()
                print(f"解析响应JSON: {json.dumps(result, ensure_ascii=False, indent=2)}")
                
                if result.get("code") == 200:
                    print("✅ 文档索引上传成功!")
                    if "data" in result:
                        data = result["data"]
                        print(f"文档名称: {data.get('document_name', 'N/A')}")
                        print(f"集合名称: {data.get('collection_name', 'N/A')}")
                        print(f"消息: {data.get('message', 'N/A')}")
                else:
                    print(f"❌ 业务逻辑失败: {result.get('message', '未知错误')}")
                    
            except json.JSONDecodeError:
                print("❌ 响应不是有效的JSON格式")
        else:
            print(f"❌ HTTP请求失败: {response.status_code}")
            
    except requests.exceptions.RequestException as e:
        print(f"❌ 网络请求异常: {e}")
    except Exception as e:
        print(f"❌ 其他异常: {e}")
    finally:
        # 关闭文件
        files['file'][1].close()
        # 清理测试文件
        import os
        if os.path.exists(test_file):
            os.remove(test_file)

def main():
    """主函数"""
    print("=" * 60)
    print("文档索引接口测试工具")
    print("=" * 60)
    
    # API基础地址
    api_base_url = "http://localhost:8080/api"
    
    # 认证token（如果需要的话）
    auth_token = None
    # auth_token = "your_jwt_token_here"  # 如果有JWT token，取消注释并填入
    
    print(f"API地址: {api_base_url}")
    print(f"认证状态: {'已启用' if auth_token else '未启用'}")
    print()
    
    # 运行测试
    test_upload_document(api_base_url, auth_token)
    
    print()
    print("=" * 60)
    print("测试完成")
    print("=" * 60)

if __name__ == "__main__":
    main()