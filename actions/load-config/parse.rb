#!/usr/bin/env ruby
# frozen_string_literal: true

require 'json'
require 'yaml'

path = ENV.fetch('CM_CONFIG_PATH')
env_name = ENV.fetch('CM_ENVIRONMENT')
pr = ENV.fetch('CM_PR_NUMBER', '').strip

doc = YAML.load_file(path)

project = doc.fetch('project')
git = doc.fetch('git')
env = doc.fetch('environments').find { |e| e['name'] == env_name }
raise "unknown environment #{env_name.inspect}" unless env

tags = {
  'Project' => project.fetch('name'),
  'Owner' => project.fetch('owner'),
  'ManagedBy' => git['managed_by'] || 'terraform',
  'Environment' => env.fetch('name')
}

cc = project['cost_center']
tags['CostCenter'] = cc if cc && !cc.to_s.strip.empty?

(doc['extra_tags'] || {}).each { |k, v| tags[k.to_s] = v.to_s }

preview = !!env['preview']
if preview
  tags['Preview'] = 'true'
  repo = git.fetch('repo').strip
  if !pr.empty?
    tags['GitLink'] = "https://github.com/#{repo}/pull/#{pr}"
    git_link = tags['GitLink']
  else
    git_link = ''
  end
else
  repo = git.fetch('repo').strip
  tags['GitLink'] = "https://github.com/#{repo}"
  git_link = tags['GitLink']
end

out_path = ENV.fetch('GITHUB_OUTPUT')
File.open(out_path, 'a') do |f|
  f.puts "project=#{tags['Project']}"
  f.puts "owner=#{tags['Owner']}"
  f.puts "environment=#{tags['Environment']}"
  f.puts "git_link=#{git_link}"
  f.puts "tags_json=#{JSON.generate(tags)}"
end
