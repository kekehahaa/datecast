NODES = [
  { name: "master1-sop-a63a", ip: "192.168.56.10", memory: 1536 },
  { name: "datecast-build", ip: "192.168.56.11", memory: 2048 }
].freeze

Vagrant.configure("2") do |config|
  config.vm.box = "bento/ubuntu-24.04"
  config.vm.synced_folder ".", "/vagrant", disabled: true

  NODES.each do |node|
    config.vm.define node[:name] do |server|
      server.vm.hostname = node[:name]
      server.vm.network "private_network", ip: node[:ip]
      server.vm.provider "virtualbox" do |vb|
        vb.name = node[:name]
        vb.memory = node[:memory]
        vb.cpus = 2
      end

      server.vm.provision "ansible" do |ansible|
        ansible.playbook = "ansible/playbook.yml"
        ansible.extra_vars = { private_ip: node[:ip] }
      end
    end
  end
end
