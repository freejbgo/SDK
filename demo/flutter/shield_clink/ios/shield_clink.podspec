Pod::Spec.new do |s|
  s.name             = 'shield_clink'
  s.version          = '0.1.0'
  s.summary          = 'Flutter bridge to Shield mobile ClinkInit'
  s.homepage         = 'https://github.com/freejbgo/SDK'
  s.license          = { :type => 'MIT' }
  s.author           = { 'Shield SDK' => 'dev@example.com' }
  s.source           = { :path => '.' }
  s.source_files     = 'Classes/**/*'
  s.dependency 'Flutter'
  s.platform         = :ios, '12.0'
  s.swift_version    = '5.0'
  s.pod_target_xcconfig = { 'DEFINES_MODULE' => 'YES' }
  # Host app must embed ShieldMobile.xcframework from sdk-core bind_ios.sh
end
