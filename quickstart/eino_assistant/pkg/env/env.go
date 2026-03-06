/*
 * Copyright 2025 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package env

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	// 尝试加载 .env 文件，先加载当前目录，如果失败则尝试上级目录
	err := godotenv.Load()
	if err != nil {
		// 如果当前目录没有 .env 文件，尝试从上级目录加载
		// 这是因为程序可能在子目录中运行（如 cmd/knowledgeindexing）
		err = godotenv.Load("../.env")
		if err != nil {
			err = godotenv.Load("../../.env")
			if err != nil {
				err = godotenv.Load("../../../.env")
				if err != nil {
					log.Printf("⚠️  [WARNING] .env file not found, using environment variables only")
					return // 不报错，允许使用环境变量
				}
			}
		}
	}

}

func MustHasEnvs(envs ...string) {
	for _, env := range envs {
		if os.Getenv(env) == "" {
			log.Fatalf("❌ [ERROR] env [%s] is required, but is not set now, please check your .env file", env)
		}
	}
}
