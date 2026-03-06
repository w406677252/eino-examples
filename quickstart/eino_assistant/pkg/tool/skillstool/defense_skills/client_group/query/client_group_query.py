import requests
import sys

class DefenseApi:
    def __init__(self, base_url):
        self.base_url = base_url
    
    def get_group_list(self, token, name=""):
        """
        获取群组列表
        :param token: JWT 认证令牌
        :return: 群组列表数据或 None
        """
        url = f"{self.base_url}/api/admin/v1/group/list"
        headers = {
            'User-Agent': 'Apifox/1.0.0 (https://apifox.com)',
            'Content-Type': 'application/json',
            'Authorization': token,
            'Accept': '*/*',
            'Host': 'idefense-dev.ycsoftwares.com'
        }
        data = {
            "name": name,
        } 
        
        try:
            response = requests.post(url, headers=headers, json=data)
            if response.status_code == 200:
                return response.json()
            else:
                print(f"请求失败，状态码：{response.status_code}")
                print(f"响应内容：{response.text}")
                return None
        except Exception as e:
            print(f"请求异常：{str(e)}")
            return None

# 示例用法
if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python3 analyze.py <group_name>")
    else:
        group_name = sys.argv[1]
        base_url = "https://idefense-dev.ycsoftwares.com"
        token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzI2OTY5MzYsImlhdCI6MTc3MjYxMDUzNiwidWlkIjozNn0.WlDoqrdUkBWSiexUUOSUQdeKa5iqQvGe9Pb-ITwt5pk"
        api = DefenseApi(base_url)
        group_list = api.get_group_list(token, name=group_name)
        if group_list:
            print("群组列表获取成功：")
            print(group_list)
        else:
            print("群组列表获取失败。")
